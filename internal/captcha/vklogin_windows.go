//go:build windows

// vklogin_windows.go — окно входа VK на WebView2.
//
// Перехватить переход до сети, как окно по CDP, go-webview2 не даёт: события
// NavigationStarting в нём нет. Зато скрипт, который окно выполняет на каждой
// новой странице до её собственного кода (Init), видит адрес целиком —
// location.href с фрагментом, — и отдаёт его в Go через Bind. Так фрагмент
// виден при любом пути VK к blank.html: редиректом сервера, переходом из JS,
// сменой фрагмента. Скрипт только читает адрес и только на blank.html (или
// при payload= во фрагменте); на страницах VK он больше ничего не делает.
// Сама blank.html VK при этом грузится из сети, но фрагмент в запрос не
// попадает никогда.
package captcha

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	webview2 "github.com/jchv/go-webview2"
)

// loginBindingName — глобальная функция, через которую скрипт окна входа
// отдаёт адрес в Go.
const loginBindingName = "__csqttCliVKLogin"

// loginJS — скрипт окна входа: на blank.html (и при payload= во фрагменте)
// отдать адрес в Go — сразу и при смене фрагмента. Только в главном фрейме.
func loginJS(binding string) string {
	hosts, _ := json.Marshal(payloadHosts)
	name, _ := json.Marshal(binding)
	path, _ := json.Marshal(blankPath)
	return `(function () {
	if (window.top !== window) { return; }
	var hosts = ` + string(hosts) + `, name = ` + string(name) + `, path = ` + string(path) + `;
	if (hosts.indexOf(window.location.hostname) < 0) { return; }
	var send, doc, timer;
	function begin() {
		send = window[name];
		if (typeof send !== "function") { return; }
		// A restored document keeps its id; a fresh document gets 128 random bits.
		if (!doc) { doc = crypto.getRandomValues(new Uint32Array(4)).join("-"); }
		send(doc, "begin", "");
		report("observe");
	}
	function report(event) {
		if (!doc) { return; }
		var l = window.location;
		if (l.pathname !== path && l.hash.indexOf("#payload=") !== 0) { return; }
		send(doc, event, l.href);
	}
	// Init runs before the page can finish a same-document OAuth redirect.
	// Read tokens immediately, but allow a loaded callback to settle before
	// reporting a missing token. Navigation discards the old document's timer.
	function settled() {
		window.clearTimeout(timer);
		if (window.location.pathname === path) {
			timer = window.setTimeout(function () { report("settled"); }, 2000);
		}
	}
	begin();
	window.addEventListener("load", function () {
		if (!doc) { begin(); }
		settled();
	}, {once: true});
	window.addEventListener("hashchange", function () {
		report("observe");
		if (document.readyState === "complete") { settled(); }
	});
	window.addEventListener("pagehide", function () {
		window.clearTimeout(timer);
		if (doc) { send(doc, "end", ""); }
	});
	window.addEventListener("pageshow", function (e) {
		if (e.persisted) { begin(); settled(); }
	});
})();`
}

// Login открывает окно со страницей входа VK и ждёт токена.
//
// Возвращается, только когда окно закрыто и профиль убран: в профиле после
// входа — cookie сессии VK. Не убрался (msedgewebview2.exe держит файлы
// дольше обычного) — Login говорит об этом в Out.
func (s *WebView2) Login(ctx context.Context) (VKToken, error) {
	authURL := s.authURL
	if authURL == "" {
		authURL = VKAuthURL
	}

	netw, err := startLoginNet(s.opts.Net, s.opts.Dial, s.opts.Out, s.opts.Logf)
	if err != nil {
		return VKToken{}, fmt.Errorf("%w: %v", ErrLoginBrowser, err)
	}
	// Аргументы браузера окна: тестовые и прокси диагностического режима.
	// Значений с пробелами у прокси нет, кавычки не нужны.
	extraArgs := strings.TrimSpace(s.extraArgs + " " + strings.Join(netw.browserArgs(), " "))

	profile, err := os.MkdirTemp("", loginProfilePrefix+"*")
	if err != nil {
		netw.close()
		return VKToken{}, fmt.Errorf("%w: каталог профиля WebView2: %v", ErrLoginBrowser, err)
	}

	result := make(chan loginStep, 1)
	report := func(st loginStep) {
		select {
		case result <- st:
		default:
		}
	}

	win := &windowHandle{}
	done := make(chan struct{})

	go func() {
		// Окно, его насос сообщений и COM живут на одной прибитой нити — как
		// у окна капчи (webview2_windows.go).
		runtime.LockOSThread()
		defer close(done)

		if err := initCOM(); err != nil {
			report(loginStep{action: loginFail, err: fmt.Errorf("%w: %v", ErrLoginBrowser, err)})
			return
		}

		var browserArgs string
		var restoreArgs func()
		if extraArgs != "" {
			browserArgs, restoreArgs = setBrowserArgs(extraArgs)
		}
		scale := dpiAwareThread() // dpi_windows.go: окно не смазано
		w := webview2.NewWithOptions(webview2.WebViewOptions{
			DataPath:                   profile,
			AdditionalBrowserArguments: browserArgs,
			WindowOptions: webview2.WindowOptions{
				Title:  "Вход VK — csqtt-cli",
				Width:  scaledSize(820, scale),
				Height: scaledSize(720, scale),
				Center: true,
			},
		})
		if restoreArgs != nil {
			restoreArgs()
		}
		if w == nil {
			report(loginStep{action: loginFail, err: fmt.Errorf("%w: окно WebView2 не открылось", ErrLoginBrowser)})
			return
		}
		win.set(w)
		defer win.clear()

		// Bind зовёт функцию на нити окна, таймер повтора — на своей, и
		// повтор уходит на нить окна через dispatch: flow живёт только там.
		flow := newLoginFlow(s.opts.Logf)
		flow.retryEmpty = true
		// Reports belong to a document, not a URL: two visits may have
		// identical callbacks. Retry budgets belong to the whole login.
		var current, pendingRetry string
		// Only documents that spent a retry are retained across history restores.
		retried := make(map[string]bool)
		var finished bool
		_ = w.Bind(loginBindingName, func(doc, event, href string) {
			if finished {
				return
			}
			switch event {
			case "begin":
				if current == doc {
					return
				}
				current, pendingRetry = doc, ""
				clear(flow.decided)
				return
			case "end":
				if current == doc {
					current, pendingRetry = "", ""
				}
				return
			case "observe", "settled":
				if current != doc || retried[doc] {
					return
				}
			default:
				return
			}
			st := flow.observe(href, event == "settled")
			switch st.action {
			case loginDone, loginFail:
				finished = true
				report(st)
				w.Destroy()
			case loginRetry:
				retried[doc] = true
				if st.delay <= 0 {
					w.Navigate(authURL)
					return
				}
				pendingRetry = doc
				time.AfterFunc(st.delay, func() {
					win.dispatch(func(w webview2.WebView) {
						if pendingRetry == doc {
							pendingRetry = ""
							w.Navigate(authURL)
						}
					})
				})
			}
		})
		w.Init(loginJS(loginBindingName))
		w.Navigate(authURL)

		if s.opened != nil {
			s.opened(w)
		}
		w.Run()
	}()

	stop := context.AfterFunc(ctx, win.close)
	defer stop()

	fmt.Fprint(netw.writer(s.opts.Out), "Открыто окно со страницей входа VK.\n"+
		"Если окна не видно, оно может оказаться за консолью: поищите его на панели задач.\n")

	var st loginStep
	select {
	case st = <-result:
	case <-done:
		// Исход и закрытие могли случиться одновременно: исход важнее.
		select {
		case st = <-result:
		default:
			st = loginStep{action: loginFail, err: ErrLoginClosed}
			if ctx.Err() != nil {
				// Окно закрыла отмена, а не человек.
				st.err = ctx.Err()
			}
		}
	case <-ctx.Done():
		st = loginStep{action: loginFail, err: ctx.Err()}
	}

	// Профиль убирается, когда окно закрыто, и не раньше: до этого его файлы
	// держит msedgewebview2.exe.
	win.close()
	<-done
	netw.close()
	removeProfile(profile)
	warnProfileLeft(s.opts.Out, profile)

	if st.action != loginDone {
		return VKToken{}, st.err
	}
	return st.token, nil
}
