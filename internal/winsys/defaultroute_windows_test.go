package winsys

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os/exec"
	"slices"
	"testing"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

func TestDefaultInterfaceTunnelType(t *testing.T) {
	for _, tc := range []struct {
		name       string
		tunnelType winipcfg.TunnelType
		excluded   bool
	}{
		{"Teredo", winipcfg.TunnelTypeTeredo, true},
		{"ISATAP", winipcfg.TunnelTypeIsatap, true},
		{"physical", winipcfg.TunnelTypeNone, false},
		{"other", winipcfg.TunnelTypeOther, false},
		{"direct", winipcfg.TunnelTypeDirect, false},
		{"6to4", winipcfg.TunnelType6to4, false},
		{"IPHTTPS", winipcfg.TunnelTypeIPHTTPS, false},
		{"unknown", winipcfg.TunnelType(999), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := excludedTunnelType(tc.tunnelType); got != tc.excluded {
				t.Fatalf("excludedTunnelType(%d) = %v, want %v", tc.tunnelType, got, tc.excluded)
			}
		})
	}
}

type observedRoute struct {
	prefix              netip.Prefix
	iface               Interface
	up                  bool
	tunnel              winipcfg.TunnelType
	routeMetric, metric uint32
}

// ActiveStore includes configured routes even on disconnected adapters.
// Join it with GetAdaptersAddresses, independently of the selector's table APIs.
func observeRoutes(t *testing.T, ipv6 bool) []observedRoute {
	t.Helper()
	family := "IPv4"
	if ipv6 {
		family = "IPv6"
	}
	query := `$ErrorActionPreference='Stop'; ConvertTo-Json -Compress -InputObject @(Get-NetRoute -PolicyStore ActiveStore -AddressFamily ` +
		family + ` | Select-Object DestinationPrefix,InterfaceIndex,RouteMetric)`
	out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", query).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("Get-NetRoute %s: PowerShell exited with code %d", family, exit.ExitCode())
		}
		t.Fatalf("Get-NetRoute %s: could not execute PowerShell", family)
	}
	var rows []struct {
		DestinationPrefix netip.Prefix
		InterfaceIndex    uint32
		RouteMetric       *uint32 // zero is valid, null is not
	}
	if err := json.Unmarshal(out, &rows); err != nil {
		t.Fatalf("Get-NetRoute %s: could not decode route observations", family)
	}
	if len(rows) == 0 {
		t.Fatalf("Get-NetRoute %s: no route observations", family)
	}
	adapters, err := winipcfg.GetAdaptersAddresses(windows.AF_UNSPEC, winipcfg.GAAFlagIncludeAllInterfaces)
	if err != nil {
		t.Fatalf("GetAdaptersAddresses %s: adapter lookup failed", family)
	}
	byIndex := make(map[uint32]*winipcfg.IPAdapterAddresses)
	for _, a := range adapters {
		index := a.IfIndex
		if ipv6 {
			index = a.IPv6IfIndex
		}
		if index != 0 {
			byIndex[index] = a
		}
	}
	var routes []observedRoute
	for _, row := range rows {
		a := byIndex[row.InterfaceIndex]
		if !row.DestinationPrefix.IsValid() || row.DestinationPrefix.Addr().Is6() != ipv6 || row.RouteMetric == nil || a == nil || a.LUID == 0 {
			t.Fatalf("incomplete %s route or adapter observation", family)
		}
		metric := a.Ipv4Metric
		if ipv6 {
			metric = a.Ipv6Metric
		}
		routes = append(routes, observedRoute{
			prefix: row.DestinationPrefix, iface: Interface{Index: row.InterfaceIndex, LUID: uint64(a.LUID)},
			up: a.OperStatus == winipcfg.IfOperStatusUp, tunnel: a.TunnelType,
			routeMetric: *row.RouteMetric, metric: metric,
		})
	}
	return routes
}

type defaultExpectation struct {
	minima []Interface
	// Compare the destination API only if the default is its sole matching row.
	compareBest bool
}

func expectedDefault(routes []observedRoute, dst netip.Addr, exclude uint64) defaultExpectation {
	var want defaultExpectation
	var lowest uint64
	matches := 0
	for _, r := range routes {
		if !r.prefix.Contains(dst) {
			continue
		}
		matches++
		if r.prefix.Bits() != 0 || !r.up || r.iface.LUID == exclude ||
			r.tunnel == winipcfg.TunnelTypeTeredo || r.tunnel == winipcfg.TunnelTypeIsatap {
			continue
		}
		cost := uint64(r.routeMetric) + uint64(r.metric)
		if len(want.minima) == 0 || cost < lowest {
			lowest = cost
			want.minima = nil
		}
		if cost == lowest {
			want.minima = append(want.minima, r.iface)
		}
	}
	want.compareBest = matches == 1 && len(want.minima) == 1
	return want
}

func (want defaultExpectation) check(got Interface, ok bool, err error, best uint32, bestErr error) error {
	if err != nil {
		return errors.New("DefaultInterface returned an error")
	}
	if ok != (len(want.minima) != 0) || ok && !slices.ContainsFunc(want.minima, func(i Interface) bool {
		return i.Index == got.Index && i.LUID == got.LUID
	}) {
		return fmt.Errorf("selection does not match eligible defaults: ok=%v, minima=%d", ok, len(want.minima))
	}
	if want.compareBest && (bestErr != nil || best != got.Index) {
		return fmt.Errorf("GetBestInterfaceEx did not confirm the sole matching default: error=%v", bestErr != nil)
	}
	return nil
}

func TestDefaultInterfaceMatchesBestRoute(t *testing.T) {
	for _, tc := range []struct {
		name string
		ipv6 bool
		dst  netip.Addr
	}{
		{"IPv4", false, netip.MustParseAddr("1.1.1.1")},
		{"IPv6", true, netip.MustParseAddr("2606:4700:4700::1111")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := expectedDefault(observeRoutes(t, tc.ipv6), tc.dst, 0)
			iface, ok, err := DefaultInterface(tc.ipv6, 0)
			best, bestErr := bestInterface(tc.dst)
			t.Logf("minima=%d compareBest=%v; DefaultInterface: ok=%v error=%v; GetBestInterfaceEx: nonzero=%v error=%v matchesSelection=%v",
				len(want.minima), want.compareBest, ok, err != nil, best != 0, bestErr != nil,
				ok && err == nil && bestErr == nil && best == iface.Index)
			if err := want.check(iface, ok, err, best, bestErr); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDefaultInterfaceOracle(t *testing.T) {
	dst := netip.MustParseAddr("192.0.2.1")
	a, b, c := Interface{Index: 1, LUID: 11}, Interface{Index: 2, LUID: 22}, Interface{Index: 3, LUID: 33}
	down := observedRoute{prefix: netip.MustParsePrefix("0.0.0.0/0"), iface: a}
	cheap := observedRoute{prefix: down.prefix, iface: b, up: true, routeMetric: 15, metric: 5}
	costly := observedRoute{prefix: down.prefix, iface: a, up: true, routeMetric: 1, metric: 40}
	specific := observedRoute{prefix: netip.MustParsePrefix("192.0.2.0/24"), iface: c, up: true}
	tied := costly
	tied.metric = 19
	for _, tc := range []struct {
		name       string
		routes     []observedRoute
		exclude    uint64
		best       uint32
		got        Interface
		ok, accept bool
	}{
		{"empty-accept-none", []observedRoute{down}, 0, a.Index, Interface{}, false, true},
		{"empty-reject-destination", []observedRoute{down}, 0, a.Index, a, true, false},
		{"unique-reject-wrong-destination", []observedRoute{cheap}, 0, a.Index, b, true, false},
		{"accept-combined-minimum", []observedRoute{costly, cheap, specific}, 0, c.Index, b, true, true},
		{"reject-higher-cost", []observedRoute{cheap, costly, specific}, 0, c.Index, a, true, false},
		{"reject-more-specific", []observedRoute{cheap, costly, specific}, 0, c.Index, c, true, false},
		{"reject-missing-default", []observedRoute{cheap}, 0, b.Index, Interface{}, false, false},
		{"tie-first", []observedRoute{cheap, tied}, 0, b.Index, b, true, true},
		{"tie-second", []observedRoute{cheap, tied}, 0, b.Index, a, true, true},
		{"reject-excluded", []observedRoute{cheap, costly}, b.LUID, b.Index, b, true, false},
		{"accept-next-after-exclusion", []observedRoute{cheap, costly}, b.LUID, b.Index, a, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := expectedDefault(tc.routes, dst, tc.exclude)
			err := want.check(tc.got, tc.ok, nil, tc.best, nil)
			if (err == nil) != tc.accept {
				t.Fatalf("check: %v; want accept=%v", err, tc.accept)
			}
		})
	}
}

func TestDefaultInterfaceExclude(t *testing.T) {
	iface, ok, err := DefaultInterface(false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Skip("нет маршрута по умолчанию IPv4")
	}
	again, ok, err := DefaultInterface(false, iface.LUID)
	if err != nil {
		t.Fatal(err)
	}
	if ok && again.LUID == iface.LUID {
		t.Fatal("excluded interface was selected again")
	}
}

func bestInterface(dst netip.Addr) (uint32, error) {
	var sa windows.Sockaddr
	if dst.Is4() {
		sa = &windows.SockaddrInet4{Addr: dst.As4()}
	} else {
		sa = &windows.SockaddrInet6{Addr: dst.As16()}
	}
	var index uint32
	err := windows.GetBestInterfaceEx(sa, &index)
	return index, err
}
