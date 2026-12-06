package supervisor

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/FreedomCats/csqtt-cli/internal/coreproc"
	"github.com/FreedomCats/csqtt-cli/internal/datapath"
)

type recordingLink struct {
	*datapath.Link
	ports []uint16
}

func (l *recordingLink) SetCorePort(port uint16) {
	l.Link.SetCorePort(port)
	l.ports = append(l.ports, port)
}

// TestRealCore stops the core after PROCESS and LISTEN, without waiting for VK.
// Run with external networking disabled: the core may try to fetch credentials.
func TestRealCore(t *testing.T) {
	path := os.Getenv("CSQTT_TEST_CORE")
	if path == "" {
		t.Skip("CSQTT_TEST_CORE is not set")
	}
	link, err := datapath.ListenLink()
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()

	recorded := &recordingLink{Link: link}
	watchdog, cancel := context.WithTimeoutCause(context.Background(), time.Minute, errors.New("core startup timed out"))
	defer cancel()
	ctx, stop := context.WithCancelCause(watchdog)
	defer stop(nil)
	requested := errors.New("observed PROCESS and LISTEN")
	var states []State
	var pid, port int
	var stopped bool
	tun, err := NewTunnel(Options{
		CorePath: path,
		Config: coreproc.Config{
			Peer:        "127.0.0.1:46000",
			Password:    "real-core-password",
			Hashes:      []string{"real-core-hash"},
			CaptchaMode: coreproc.CaptchaModeWebView,
		},
		Link:     recorded,
		Datapath: &fakeDatapath{},
		OnTransition: func(tr Transition) {
			states = append(states, tr.To)
		},
		OnMessage: func(m coreproc.Message) {
			switch e := m.(type) {
			case coreproc.PIDEvent:
				pid = e.PID
			case coreproc.ListenEvent:
				port = e.Port
			case coreproc.StoppedEvent:
				stopped = true
			}
			if pid > 0 && port > 0 && port <= 65535 && ctx.Err() == nil {
				stop(requested)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := tun.Run(ctx); err != nil {
		t.Errorf("Run() = %v, want nil", err)
	}
	if cause := context.Cause(ctx); cause != requested {
		t.Errorf("stop cause = %v, want %v (PROCESS %d, LISTEN %d)", cause, requested, pid, port)
	}
	if !slices.Equal(states, []State{StateStarting, StateStopping}) {
		t.Errorf("states = %v, want Starting then Stopping", states)
	}
	if !stopped {
		t.Error("core did not acknowledge shutdown with STOPPED")
	}
	if pid > 0 && alive(pid) {
		t.Errorf("core (pid %d) is still alive after Run", pid)
	}
	if !slices.Equal(recorded.ports, []uint16{uint16(port), 0}) {
		t.Errorf("SetCorePort calls = %v, want [%d 0]", recorded.ports, port)
	}
}
