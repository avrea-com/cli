package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
)

const deviceTestSecret = "private-device-secret"

var deviceTestKey = "avk_" + strings.Repeat("a", 43)

type deviceTestReply struct {
	status int
	data   any
	retry  string
}
type deviceTestFlow struct {
	mu                          sync.Mutex
	d                           Dependencies
	start, metadata             map[string]any
	wantStartForm               url.Values
	replies                     []deviceTestReply
	polls, waits                []time.Duration
	now                         time.Time
	startDuration, pollDuration time.Duration
	requests                    []string
	host                        string
	opened                      chan string
	wantKey                     string
}

func newDeviceTestFlow(t *testing.T) *deviceTestFlow {
	t.Helper()
	d, _, _ := testDeps(t)
	d.Hostname = func() (string, error) { return "", nil }
	d.DeviceOS = func() (string, error) { return "", nil }
	f := &deviceTestFlow{d: d, now: time.Unix(0, 0), wantKey: deviceTestKey}
	f.wantStartForm = url.Values{"client_id": {"avr-cli"}, "scope": {"avrea"}}
	f.start = map[string]any{"device_code": deviceTestSecret, "user_code": "BCDF-GHJK", "verification_uri": "https://console.example.com/device", "verification_uri_complete": "https://console.example.com/device?user_code=BCDF-GHJK", "expires_in": 600, "interval": 5}
	f.replies = []deviceTestReply{{200, map[string]any{"access_token": deviceTestKey, "token_type": "Bearer", "expires_in": 7776000, "scope": "avrea"}, ""}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.requests = append(f.requests, r.Method+" "+r.URL.Path)
		if strings.HasPrefix(r.URL.Path, "/oauth/") || strings.HasPrefix(r.URL.Path, "/.well-known/") {
			if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
				t.Error("existing credentials leaked into device flow")
			}
			if r.Header.Get("User-Agent") == "" {
				t.Error("missing user agent")
			}
		}
		var data any
		switch r.URL.Path {
		case "/.well-known/oauth-authorization-server":
			data = f.metadata
		case "/oauth/device_authorization":
			if r.Method != "POST" {
				t.Error("wrong authorization method")
			}
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if !reflect.DeepEqual(r.PostForm, f.wantStartForm) {
				t.Errorf("start form %v want %v", r.PostForm, f.wantStartForm)
			}
			f.now = f.now.Add(f.startDuration)
			data = f.start
		case "/oauth/token":
			if r.Method != "POST" {
				t.Error("wrong token method")
			}
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if len(r.PostForm) != 3 || r.PostForm.Get("client_id") != "avr-cli" || r.PostForm.Get("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" || r.PostForm.Get("device_code") != deviceTestSecret {
				t.Error("wrong token request")
			}
			f.polls = append(f.polls, f.now.Sub(time.Unix(0, 0)))
			f.now = f.now.Add(f.pollDuration)
			if len(f.replies) == 0 {
				t.Error("unexpected additional poll")
				w.WriteHeader(400)
				return
			}
			reply := f.replies[0]
			f.replies = f.replies[1:]
			if reply.status == 0 {
				conn, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				_ = conn.Close()
				return
			}
			if reply.retry != "" {
				w.Header().Set("Retry-After", reply.retry)
			}
			w.WriteHeader(reply.status)
			data = reply.data
		case "/users/me":
			if r.Header.Get("Authorization") != "Bearer "+f.wantKey {
				t.Error("new key not used")
			}
			data = map[string]any{"email": "fixture@example.test"}
		case "/users/me/organizations":
			data = map[string]any{"data": []any{map[string]any{"organization_id": "org-fixture", "slug": "fixture"}}}
		default:
			t.Error("unexpected request", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		if err := json.NewEncoder(w).Encode(data); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	f.host = server.URL
	f.metadata = map[string]any{"issuer": server.URL, "device_authorization_endpoint": server.URL + "/oauth/device_authorization", "token_endpoint": server.URL + "/oauth/token"}
	f.d.HTTP = server.Client()
	f.d.LoadConfig = func() (config.Config, error) { return config.Config{Host: server.URL, Token: "old-secret"}, nil }
	f.d.Now = func() time.Time { f.mu.Lock(); defer f.mu.Unlock(); return f.now }
	f.d.Wait = func(ctx context.Context, delay time.Duration) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.waits = append(f.waits, delay)
		f.now = f.now.Add(delay)
		return ctx.Err()
	}
	f.opened = make(chan string, 1)
	f.d.OpenBrowser = func(_ context.Context, target string) error { f.opened <- target; return nil }
	return f
}

func TestDeviceLoginOpensTheLinkOnlyWhereABrowserReachesThePerson(t *testing.T) {
	const link = "https://console.example.com/device?user_code=BCDF-GHJK"
	for _, tc := range []struct {
		name string
		env  map[string]string
		args []string
		open bool
	}{
		// DISPLAY makes a desktop session of every platform the tests run on.
		{"desktop session", map[string]string{"DISPLAY": ":0"}, nil, true},
		{"opted out", map[string]string{"DISPLAY": ":0"}, []string{"--no-browser"}, false},
		{"over SSH", map[string]string{"DISPLAY": ":0", "SSH_CONNECTION": "192.0.2.1 50000 192.0.2.2 22"}, nil, false},
		{"in CI", map[string]string{"DISPLAY": ":0", "CI": "true"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDeviceTestFlow(t)
			f.d.Getenv = func(key string) string { return tc.env[key] }
			if code := Execute(t.Context(), append([]string{"auth", "device-login", "--no-qr"}, tc.args...), f.d); code != 0 {
				t.Fatal(code, f.d.Err)
			}
			text := fmt.Sprint(f.d.Out)
			if !strings.Contains(text, link) {
				t.Fatal("link not displayed", text)
			}
			if said := strings.Contains(text, "Opening it in the browser on this machine. If nothing opens, use the link above."); said != tc.open {
				t.Fatal(text)
			}
			if !tc.open {
				if len(f.opened) != 0 {
					t.Fatal("opened a browser")
				}
				return
			}
			if got := <-f.opened; got != link {
				t.Fatal(got)
			}
		})
	}
}

func TestDeviceLoginSaysWhenNoBrowserOpened(t *testing.T) {
	f := newDeviceTestFlow(t)
	f.d.Getenv = func(key string) string { return map[string]string{"DISPLAY": ":0"}[key] }
	f.d.OpenBrowser = func(context.Context, string) error { return errors.New("no opener") }
	if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
		t.Fatal(code, f.d.Err)
	}
	if out := fmt.Sprint(f.d.Out); strings.Contains(out, "Opening it") {
		t.Fatal(out)
	}
	if stderr := fmt.Sprint(f.d.Err); !strings.Contains(stderr, "Could not open a browser on this machine. Open the link above.") {
		t.Fatal(stderr)
	}
	if got := f.d.Store.Read().Value(f.host, "token"); got != deviceTestKey {
		t.Fatal("key not saved")
	}
}

// A configured browser may run until it is closed, so the login must finish
// while it is still running.
func TestDeviceLoginDoesNotWaitForAConfiguredBrowser(t *testing.T) {
	f := newDeviceTestFlow(t)
	f.d.Getenv = func(key string) string { return map[string]string{"AVR_BROWSER": "w3m", "SSH_TTY": "/dev/pts/0"}[key] }
	started, release := make(chan string, 1), make(chan struct{})
	// It exits with a failure once the login is over, as a browser the person
	// closes can: that is not reported as a browser that did not open.
	f.d.OpenBrowser = func(_ context.Context, target string) error {
		started <- target
		<-release
		return errors.New("exit status 1")
	}
	defer close(release)
	if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
		t.Fatal(code, f.d.Err)
	}
	if got := <-started; got != "https://console.example.com/device?user_code=BCDF-GHJK" {
		t.Fatal(got)
	}
	if stderr := fmt.Sprint(f.d.Err); strings.Contains(stderr, "Could not open") {
		t.Fatal(stderr)
	}
	if got := f.d.Store.Read().Value(f.host, "token"); got != deviceTestKey {
		t.Fatal("key not saved")
	}
}

func TestDeviceHasBrowser(t *testing.T) {
	ssh := "192.0.2.1 50000 192.0.2.2 22"
	for _, tc := range []struct {
		goos string
		env  map[string]string
		want bool
	}{
		{"darwin", nil, true},
		{"windows", nil, true},
		{"linux", nil, false},
		{"linux", map[string]string{"DISPLAY": ":0"}, true},
		{"linux", map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, true},
		{"freebsd", nil, false},
		{"darwin", map[string]string{"SSH_CONNECTION": ssh}, false},
		{"darwin", map[string]string{"SSH_TTY": "/dev/ttys001"}, false},
		{"darwin", map[string]string{"SSH_CLIENT": "192.0.2.1 50000 22"}, false},
		{"linux", map[string]string{"DISPLAY": "localhost:10.0", "SSH_TTY": "/dev/pts/0"}, false},
		// BROWSER stands in for a graphical session, as in WSL or a container.
		{"linux", map[string]string{"BROWSER": "helper"}, true},
		// Over SSH it usually comes from the remote account's own settings.
		{"linux", map[string]string{"BROWSER": "w3m", "SSH_CONNECTION": ssh}, false},
		{"darwin", map[string]string{"BROWSER": "w3m", "SSH_TTY": "/dev/ttys001"}, false},
		{"linux", map[string]string{"AVR_BROWSER": "helper"}, true},
		{"linux", map[string]string{"AVR_BROWSER": "helper", "SSH_CONNECTION": ssh}, true},
		{"darwin", map[string]string{"CI": "true"}, false},
		{"linux", map[string]string{"CI": "true", "AVR_BROWSER": "helper", "DISPLAY": ":0"}, false},
		{"darwin", map[string]string{"AVR_IN_AUTOMATION": "1"}, false},
		{"windows", map[string]string{"JENKINS_URL": "https://jenkins.example.test/"}, false},
		{"darwin", map[string]string{"TEAMCITY_VERSION": "2026.1"}, false},
		{"windows", map[string]string{"TF_BUILD": "True"}, false},
	} {
		if got := deviceHasBrowser(tc.goos, func(key string) string { return tc.env[key] }); got != tc.want {
			t.Errorf("%s %v: %v", tc.goos, tc.env, got)
		}
	}
}

func TestAuthStatusShowsWhenTheStoredKeySignedIn(t *testing.T) {
	f := newDeviceTestFlow(t)
	if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr", "--no-browser"}, f.d); code != 0 {
		t.Fatal(code, f.d.Err)
	}
	f.d.LoadConfig = func() (config.Config, error) { return config.Config{Host: f.host, Token: deviceTestKey}, nil }
	status := func(args ...string) string {
		t.Helper()
		d, out, stderr := testDeps(t)
		d.Store, d.HTTP, d.LoadConfig, d.Now = f.d.Store, f.d.HTTP, f.d.LoadConfig, f.d.Now
		if code := Execute(t.Context(), append([]string{"auth", "status"}, args...), d); code != 0 {
			t.Fatal(code, stderr)
		}
		return out.String()
	}
	f.mu.Lock()
	signedIn := f.now.UTC().Format(time.RFC3339)
	f.now = f.now.Add(3 * time.Hour)
	f.mu.Unlock()
	if text := status(); !strings.Contains(text, "Signed in    3h ago ("+signedIn+")") {
		t.Fatal(text)
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(status("--json", "signed_in_at")), &record); err != nil || record["signed_in_at"] != signedIn {
		t.Fatal(record, err)
	}
	absent := func(reason string) {
		t.Helper()
		if text := status(); strings.Contains(text, "Signed in") {
			t.Fatal(reason, text)
		}
		if err := json.Unmarshal([]byte(status("--json", "signed_in_at")), &record); err != nil || record["signed_in_at"] != nil {
			t.Fatal(reason, record, err)
		}
	}
	if err := f.d.Store.Set(f.host, "signed_in_at", "yesterday"); err != nil {
		t.Fatal(err)
	}
	absent("a time that is not a timestamp")
	if err := f.d.Store.Set(f.host, "signed_in_at", signedIn); err != nil {
		t.Fatal(err)
	}
	// A CLI that records no sign-in time replaces the key and keeps the
	// fields it does not know, as does a key from AVR_TOKEN.
	other := "avk_" + strings.Repeat("b", 43)
	if err := f.d.Store.Set(f.host, "token", other); err != nil {
		t.Fatal(err)
	}
	f.d.LoadConfig = func() (config.Config, error) { return config.Config{Host: f.host, Token: other}, nil }
	f.mu.Lock()
	f.wantKey = other
	f.mu.Unlock()
	absent("a time recorded for another key")
}

func TestDeviceLoginStoresCredentialAndPinsOnlyOrganization(t *testing.T) {
	f := newDeviceTestFlow(t)
	f.replies = append([]deviceTestReply{{400, map[string]any{"error": "authorization_pending"}, ""}}, f.replies...)
	if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
		t.Fatal(code, f.d.Err)
	}
	if got := f.d.Store.Read().Value(f.host, "token"); got != deviceTestKey {
		t.Fatal("key not saved")
	}
	if got := f.d.Store.Read().Value(f.host, "default_org"); got != "org-fixture" {
		t.Fatal("org not pinned", got)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !reflect.DeepEqual(f.polls, []time.Duration{5 * time.Second, 10 * time.Second}) {
		t.Fatal(f.polls)
	}
	text := fmt.Sprint(f.d.Out, f.d.Err)
	if strings.Contains(text, deviceTestSecret) || strings.Contains(text, deviceTestKey) {
		t.Fatal("secret leaked")
	}
	if !strings.Contains(text, "Logged in as fixture@example.test") || !strings.Contains(text, "Default organization: fixture (org-fixture)") {
		t.Fatal(text)
	}
}

func TestDevicePollingBackoffAndDeadline(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		before                       []deviceTestReply
		expires, startTime, pollTime int
		want                         []time.Duration
		errorText                    string
	}{
		{"slow down persists", []deviceTestReply{{400, map[string]any{"error": "slow_down"}, ""}, {400, map[string]any{"error": "authorization_pending"}, ""}, {400, map[string]any{"error": "slow_down"}, ""}}, 600, 0, 0, []time.Duration{5, 15, 25, 40}, ""},
		{"network backoff resets", []deviceTestReply{{0, nil, ""}, {400, map[string]any{"error": "authorization_pending"}, ""}}, 600, 0, 0, []time.Duration{5, 15, 20}, ""},
		{"network exponential", []deviceTestReply{{0, nil, ""}, {0, nil, ""}}, 600, 0, 0, []time.Duration{5, 15, 35}, ""},
		{"server retry after", []deviceTestReply{{503, nil, "12"}, {429, nil, "7"}}, 600, 0, 0, []time.Duration{5, 17, 24}, ""},
		{"no poll at expiry", nil, 5, 0, 0, nil, deviceExpired},
		{"startup uses lifetime", nil, 10, 6, 0, nil, deviceExpired},
		{"eligible poll may finish", nil, 10, 0, 8, []time.Duration{5}, ""},
		{"network expiry", []deviceTestReply{{0, nil, ""}}, 10, 0, 0, []time.Duration{5}, "Could not complete device login before expiry"},
		{"server expiry", []deviceTestReply{{503, nil, "99999999999999999999999999999"}}, 600, 0, 0, []time.Duration{5}, "HTTP 503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDeviceTestFlow(t)
			f.start["expires_in"] = tc.expires
			f.startDuration = time.Duration(tc.startTime) * time.Second
			f.pollDuration = time.Duration(tc.pollTime) * time.Second
			f.replies = append(tc.before, f.replies...)
			_, _, api, err := f.d.defaults().load()
			if err != nil {
				t.Fatal(err)
			}
			key, err := deviceLogin(t.Context(), f.d.defaults(), api, false, true, false)
			if tc.errorText == "" {
				if err != nil || key != deviceTestKey {
					t.Fatal(key, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.errorText) {
				t.Fatal(err)
			}
			want := append([]time.Duration(nil), tc.want...)
			for i := range want {
				want[i] *= time.Second
			}
			f.mu.Lock()
			defer f.mu.Unlock()
			if !reflect.DeepEqual(f.polls, want) {
				t.Fatalf("polls %v want %v", f.polls, want)
			}
		})
	}
}

func TestDeviceValidationPreservesExistingCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       any
		target      string
	}{
		{"empty device code", "device_code", "", "start"}, {"missing device code", "device_code", nil, "start"},
		{"unicode code", "user_code", "BCDF-é", "start"}, {"terminal code", "user_code", "secret\x1b[0m", "start"},
		{"long code", "user_code", strings.Repeat("a", 33), "start"}, {"boolean expiry", "expires_in", true, "start"},
		{"float expiry", "expires_in", 1.5, "start"}, {"long expiry", "expires_in", 86401, "start"}, {"zero interval", "interval", 0, "start"},
		{"string interval", "interval", "5", "start"}, {"unsafe link", "verification_uri", "http://evil.test/device", "start"},
		{"origin mismatch", "verification_uri_complete", "https://evil.test/device", "start"},
		{"issuer mismatch", "issuer", "https://evil.test", "metadata"}, {"token exfiltration", "token_endpoint", "https://evil.test/token", "metadata"},
		{"credentialed endpoint", "device_authorization_endpoint", "https://user:secret@api.test/device", "metadata"},
		{"bad token", "access_token", "server-secret", "token"}, {"wrong scope", "scope", "other", "token"},
		{"wrong type", "token_type", "Basic", "token"}, {"string expiry", "expires_in", "60", "token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDeviceTestFlow(t)
			switch tc.target {
			case "start":
				f.start[tc.field] = tc.value
			case "metadata":
				f.metadata[tc.field] = tc.value
			case "token":
				f.replies[0].data.(map[string]any)[tc.field] = tc.value
			}
			if err := f.d.Store.Set(f.host, "token", "old-secret"); err != nil {
				t.Fatal(err)
			}
			if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 1 {
				t.Fatal(code, f.d.Err)
			}
			if f.d.Store.Read().Value(f.host, "token") != "old-secret" {
				t.Fatal("old credential overwritten")
			}
			text := fmt.Sprint(f.d.Out, f.d.Err)
			for _, secret := range []string{deviceTestSecret, deviceTestKey, "server-secret", "old-secret"} {
				if strings.Contains(text, secret) {
					t.Fatal("secret leaked")
				}
			}
		})
	}
}

func TestDeviceSafeURLs(t *testing.T) {
	for _, value := range []string{"http://api.example.com", "https://user:pass@api.test", "https://api.test/#fragment", "https://api.test/\n", "https://api.test/\u00a0", "https://api.test:65536", "//api.test", "file:///tmp/token"} {
		if _, err := deviceSafeURL(value, false); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
	for _, value := range []string{"https://api.test/token", "http://localhost:80", "http://127.0.0.1:1234", "http://[::1]:1234"} {
		if _, err := deviceSafeURL(value, false); err != nil {
			t.Errorf("rejected %q: %v", value, err)
		}
	}
	left, _ := deviceSafeURL("https://API.TEST:443/x", false)
	right, _ := deviceSafeURL("https://api.test/y", false)
	if deviceOrigin(left) != deviceOrigin(right) {
		t.Fatal("default port or case mismatch")
	}
}

func TestDeviceCancellationDoesNotPollOrSave(t *testing.T) {
	f := newDeviceTestFlow(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f.d.Wait = func(context.Context, time.Duration) error { cancel(); return ctx.Err() }
	_, _, api, err := f.d.defaults().load()
	if err != nil {
		t.Fatal(err)
	}
	_, err = deviceLogin(ctx, f.d.defaults(), api, false, true, false)
	f.mu.Lock()
	defer f.mu.Unlock()
	if !errors.Is(err, context.Canceled) || len(f.polls) != 0 {
		t.Fatal(err, f.polls)
	}
}

func TestDeviceRedirectIsNotFollowed(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Redirect(w, r, "/secret", http.StatusFound)
	}))
	defer server.Close()
	d, _, _ := testDeps(t)
	d.HTTP = server.Client()
	d.LoadConfig = func() (config.Config, error) { return config.Config{Host: server.URL}, nil }
	if code := Execute(t.Context(), []string{"auth", "device-login"}, d); code != 1 || requests != 1 {
		t.Fatal(code, requests, d.Err)
	}
}

func TestDeviceQRPresentation(t *testing.T) {
	if got := deviceQRText([][]bool{{false, false, true, true}, {false, true, false, true}}); got != "\x1b[37m\x1b[40m█▀▄ \x1b[0m\n" {
		t.Fatal(got)
	}
	for _, mode := range []string{"pipe", "dumb", "narrow", "no-color", "encoding", "terminal"} {
		t.Run(mode, func(t *testing.T) {
			d, out, _ := testDeps(t)
			d.IsTerminal = func() bool { return mode != "pipe" }
			d.Getenv = func(key string) string {
				switch {
				case key == "TERM" && mode == "dumb":
					return "dumb"
				case key == "COLUMNS" && mode == "narrow":
					return "20"
				case key == "PYTHONIOENCODING" && mode == "encoding":
					return "ascii"
				}
				return ""
			}
			d.ColorEnabled = func() bool { return mode != "no-color" }
			if err := showDeviceQR(d, "https://console.example.com/device?user_code=BCDF-GHJK"); err != nil {
				t.Fatal(err)
			}
			if (out.Len() > 0) != (mode == "terminal") {
				t.Fatal(out.String())
			}
		})
	}
}

func TestDeviceInvalidJSON(t *testing.T) {
	for _, body := range []string{"{", `{"issuer":"secret"} {}`, `["secret"]`, strings.Repeat("x", (1<<20)+1)} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
		c := deviceClient{http: server.Client(), userAgent: "avr/test"}
		r, err := c.request(t.Context(), server.URL, nil)
		server.Close()
		if err != nil || r.fields != nil {
			t.Fatal(err, "accepted malformed body")
		}
	}
}

func TestDeviceCompletionSavesBeforeOptionalRequests(t *testing.T) {
	d, out, stderr := testDeps(t)
	cfg := config.Config{Host: "https://api.example.test"}
	requests := 0
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if d.Store.Read().Value(cfg.Host, "token") != deviceTestKey {
			t.Error("profile requested before credential saved")
		}
		return nil, errors.New("private-transport-secret")
	})}
	api := client.New(cfg, d.HTTP, "avr/test")
	if err := completeLogin(t.Context(), d.defaults(), cfg, d.Store, api, deviceTestKey); err != nil {
		t.Fatal(err)
	}
	if requests != 2 || !strings.Contains(out.String(), "Authentication complete.") || strings.Contains(stderr.String(), "private-transport-secret") {
		t.Fatal(requests, out, stderr)
	}
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := &config.Store{Path: filepath.Join(path, "hosts.json")}
	err := completeLogin(t.Context(), d.defaults(), cfg, store, api, deviceTestKey)
	if err == nil || !strings.Contains(err.Error(), "Could not save credentials to "+store.Path) || !strings.Contains(err.Error(), "avr auth device-login or avr auth login again") || requests != 2 {
		t.Fatal(err, requests)
	}
}

func TestDeviceDefaultIntervalAndManualCode(t *testing.T) {
	f := newDeviceTestFlow(t)
	delete(f.start, "interval")
	delete(f.start, "verification_uri_complete")
	if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
		t.Fatal(code, f.d.Err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !reflect.DeepEqual(f.polls, []time.Duration{5 * time.Second}) || !strings.Contains(fmt.Sprint(f.d.Out), "Code: BCDF-GHJK") {
		t.Fatal(f.polls, f.d.Out)
	}
}

func TestDeviceTransportErrorsNeverExposeSecrets(t *testing.T) {
	d, _, stderr := testDeps(t)
	d.LoadConfig = func() (config.Config, error) { return config.Config{Host: "https://api.example.test"}, nil }
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New(deviceTestSecret) })}
	if code := Execute(t.Context(), []string{"auth", "device-login"}, d); code != 1 || strings.Contains(stderr.String(), deviceTestSecret) || !strings.Contains(stderr.String(), "Could not reach Avrea while trying to sign in with device login") {
		t.Fatal(code, stderr)
	}
}

func TestDeviceLoginStartIncludesOnlyAvailableDeviceDetails(t *testing.T) {
	for _, tc := range []struct {
		name, hostname, deviceOS string
		hostnameErr, osErr       error
		wantName, wantOS         string
	}{
		{"both available", "avr-minis-01", "macOS 15.3", nil, nil, "avr-minis-01", "macOS 15.3"},
		{"hostname failed", "ignored", "macOS 15.3", errors.New("hostname failed"), nil, "", "macOS 15.3"},
		{"hostname empty", "", "macOS 15.3", nil, nil, "", "macOS 15.3"},
		{"OS failed", "avr-minis-01", "ignored", nil, errors.New("OS failed"), "avr-minis-01", ""},
		{"OS empty", "avr-minis-01", "", nil, nil, "avr-minis-01", ""},
		{"both unavailable", "", "", errors.New("hostname failed"), errors.New("OS failed"), "", ""},
		{"truncate ASCII", strings.Repeat("a", 65), strings.Repeat("b", 65), nil, nil, strings.Repeat("a", 64), strings.Repeat("b", 64)},
		{"truncate Unicode", strings.Repeat("ä", 65), strings.Repeat("界", 65), nil, nil, strings.Repeat("ä", 64), strings.Repeat("界", 64)},
		{"exactly 64 characters", strings.Repeat("a", 64), strings.Repeat("b", 64), nil, nil, strings.Repeat("a", 64), strings.Repeat("b", 64)},
		{"domain dropped", "build-01.corp.example.com", "", nil, nil, "build-01", ""},
		{"trailing dot dropped", "build-01.", "", nil, nil, "build-01", ""},
		{"leading dot leaves nothing", ".corp.example.com", "", nil, nil, "", ""},
		{"truncate after dropping domain", strings.Repeat("a", 65) + ".corp.example.com", "", nil, nil, strings.Repeat("a", 64), ""},
		{"IPv4 address kept", "192.0.2.10", "", nil, nil, "192.0.2.10", ""},
		{"IPv6 address kept", "2001:db8::10", "", nil, nil, "2001:db8::10", ""},
		{"IPv6 address with zone kept", "fe80::1%eth0", "", nil, nil, "fe80::1%eth0", ""},
		{"IPv4 address with trailing dot kept", "192.0.2.10.", "", nil, nil, "192.0.2.10", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDeviceTestFlow(t)
			f.d.Hostname = func() (string, error) { return tc.hostname, tc.hostnameErr }
			f.d.DeviceOS = func() (string, error) { return tc.deviceOS, tc.osErr }
			if tc.wantName != "" {
				f.wantStartForm.Set("device_name", tc.wantName)
			}
			if tc.wantOS != "" {
				f.wantStartForm.Set("device_os", tc.wantOS)
			}
			if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
				t.Fatal(code, f.d.Err)
			}
		})
	}
}

func TestDeviceLoginOmitsDeviceDetailsOnRequest(t *testing.T) {
	f := newDeviceTestFlow(t)
	unexpected := func() (string, error) { t.Error("read device details after opt-out"); return "unexpected", nil }
	f.d.Hostname, f.d.DeviceOS = unexpected, unexpected
	if code := Execute(t.Context(), []string{"auth", "device-login", "--no-device-details"}, f.d); code != 0 {
		t.Fatal(code, f.d.Err)
	}
}

func TestDeviceLoginOmitsDeviceDetailsWhenDoNotTrackIsSet(t *testing.T) {
	for _, value := range []string{"1", "true", "TRUE", "yes", " 1 "} {
		t.Run(fmt.Sprintf("%q", value), func(t *testing.T) {
			f := newDeviceTestFlow(t)
			unexpected := func() (string, error) { t.Error("read device details with DO_NOT_TRACK set"); return "unexpected", nil }
			f.d.Hostname, f.d.DeviceOS = unexpected, unexpected
			f.d.Getenv = func(key string) string { return map[string]string{"DO_NOT_TRACK": value}[key] }
			if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
				t.Fatal(code, f.d.Err)
			}
		})
	}
}

func TestDeviceLoginSendsDeviceDetailsWhenDoNotTrackIsOff(t *testing.T) {
	for _, value := range []string{"", "0", "false", "False", " 0 "} {
		t.Run(fmt.Sprintf("%q", value), func(t *testing.T) {
			f := newDeviceTestFlow(t)
			f.d.Hostname = func() (string, error) { return "avr-minis-01", nil }
			f.d.DeviceOS = func() (string, error) { return "macOS 15.3", nil }
			f.d.Getenv = func(key string) string { return map[string]string{"DO_NOT_TRACK": value}[key] }
			f.wantStartForm.Set("device_name", "avr-minis-01")
			f.wantStartForm.Set("device_os", "macOS 15.3")
			if code := Execute(t.Context(), []string{"auth", "device-login", "--no-qr"}, f.d); code != 0 {
				t.Fatal(code, f.d.Err)
			}
		})
	}
}

func TestParseOSRelease(t *testing.T) {
	for _, tc := range []struct{ name, data, want string }{
		{"pretty name", `NAME=Fedora
VERSION_ID=44
PRETTY_NAME="Fedora Linux 44 (Workstation Edition)"`, "Fedora Linux 44 (Workstation Edition)"},
		{"name and version", "NAME=Ubuntu\nVERSION_ID=24.04", "Ubuntu 24.04"},
		{"name only", "NAME=Debian", "Debian"},
		{"version only", "VERSION_ID=44", "Linux 44"},
		{"last assignment wins", "PRETTY_NAME=Old\nPRETTY_NAME=\nNAME=Ubuntu\nVERSION_ID=24.04", "Ubuntu 24.04"},
		{"empty pretty name falls back", "PRETTY_NAME=\nNAME=Ubuntu\nVERSION_ID=24.04", "Ubuntu 24.04"},
		{"single quotes and comments", "# PRETTY_NAME=Wrong\n NAME='Fedora Linux' # distribution\nVERSION_ID='44' # version", "Fedora Linux 44"},
		{"comment with quotes", `PRETTY_NAME="Example Linux" # user's "version`, "Example Linux"},
		{"escaped separator", `PRETTY_NAME=Foo\ #1`, "Foo #1"},
		{"quoted hash", `PRETTY_NAME="Example #1" # comment`, "Example #1"},
		{"double quote escapes", `PRETTY_NAME="Example \"OS\" \\ \$"`, "Example \"OS\" \\ $"},
		{"malformed quote falls back", "PRETTY_NAME=\"broken\nNAME=Ubuntu\nVERSION_ID=24.04", "Ubuntu 24.04"},
		{"value starting with hash", `PRETTY_NAME=#1\ Linux`, "#1 Linux"},
		{"hash after leading space is a comment", "NAME=Debian\nPRETTY_NAME= #comment", "Debian"},
		{"only empty pretty name defaults", `PRETTY_NAME=""`, "Linux"},
		{"no known keys defaults", "ID=fedora", "Linux"},
		{"empty defaults", "", "Linux"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseOSRelease([]byte(tc.data)); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestWindowsVersionName(t *testing.T) {
	for _, tc := range []struct {
		major, minor, build uint32
		want                string
	}{
		{10, 0, 22631, "Windows 11 build 22631"},
		{10, 0, 22000, "Windows 11 build 22000"},
		{10, 0, 21999, "Windows 10 build 21999"},
		{10, 0, 19045, "Windows 10 build 19045"},
		{6, 3, 9600, "Windows 6.3 build 9600"},
	} {
		if got := windowsVersionName(tc.major, tc.minor, tc.build, windowsWorkstation); got != tc.want {
			t.Errorf("windowsVersionName(%d, %d, %d) = %q, want %q", tc.major, tc.minor, tc.build, got, tc.want)
		}
	}
}

func TestWindowsServerVersionName(t *testing.T) {
	for _, tc := range []struct {
		build       uint32
		productType byte
		want        string
	}{
		{20348, 3, "Windows Server build 20348"},
		{26100, 2, "Windows Server build 26100"},
	} {
		if got := windowsVersionName(10, 0, tc.build, tc.productType); got != tc.want {
			t.Errorf("got %q want %q", got, tc.want)
		}
	}
}

func TestParseSystemVersionPlist(t *testing.T) {
	for _, tc := range []struct{ name, data, want string }{
		{"product version", `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>ProductName</key><string>macOS</string><key>ProductVersion</key><string>15.3</string><key>ProductBuildVersion</key><string>24D60</string></dict></plist>`, "macOS 15.3"},
		{"missing product version", `<plist><dict><key>ProductName</key><string>macOS</string></dict></plist>`, ""},
		{"empty product version", `<plist><dict><key>ProductVersion</key><string></string></dict></plist>`, ""},
		{"wrong value type", `<plist><dict><key>ProductVersion</key><integer>15</integer></dict></plist>`, ""},
		{"malformed", `<plist><dict><key>ProductVersion</key><string>15.3</string>`, ""},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseSystemVersionPlist([]byte(tc.data)); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
