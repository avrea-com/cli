package client

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"

	"github.com/avrea-com/cli/config"
	"github.com/klauspost/compress/zstd"
)

var errArtifactRedirectRefused = errors.New("artifact download redirect refused")

// DownloadError deliberately excludes URLs, credentials and transport internals.
type DownloadError struct{}

func (*DownloadError) Error() string {
	return "Artifact request failed: connection or stream interrupted"
}

type downloadBody struct {
	source       io.Reader
	body         io.Closer
	ctx          context.Context
	cancel       context.CancelFunc
	timer        *time.Timer
	idle         time.Duration
	finish       func()
	decoderClose func()
}

func (b *downloadBody) Read(p []byte) (int, error) {
	n, err := b.source.Read(p)
	if n > 0 {
		b.timer.Reset(b.idle)
	}
	if err != nil && err != io.EOF {
		if b.ctx.Err() != nil {
			return n, b.ctx.Err()
		}
		return n, &DownloadError{}
	}
	return n, err
}
func (b *downloadBody) Close() error {
	b.timer.Stop()
	b.cancel()
	if b.decoderClose != nil {
		b.decoderClose()
	}
	err := b.body.Close()
	b.finish()
	return err
}

type downloadMode int

const (
	decodedDownload downloadMode = iota
	invoiceDownload
	artifactDownload
)

// DownloadArtifact accepts either the API stream or one 307 to signed HTTPS
// storage. Only the initial API request carries the bearer token. Progress
// resets the inactivity timeout. The caller must close the body.
func (c *Client) DownloadArtifact(ctx context.Context, path string) (io.ReadCloser, error) {
	return c.download(ctx, path, artifactDownload)
}

// DownloadDecoded supports opaque analysis artifacts with the same compression
// negotiation as Python. The decoded bytes stream without the JSON size limit.
func (c *Client) DownloadDecoded(ctx context.Context, path string) (io.ReadCloser, error) {
	return c.download(ctx, path, decodedDownload)
}

// DownloadInvoice follows PDF redirects without forwarding API credentials
// outside the original origin.
func (c *Client) DownloadInvoice(ctx context.Context, path string) (io.ReadCloser, error) {
	return c.download(ctx, path, invoiceDownload)
}

func invoiceRedirect(req *http.Request, via []*http.Request) error {
	// Invoice paths and intermediate signed URLs are private, even without
	// an Authorization header. Match the Python client's no-referrer behavior.
	req.Header.Del("Referer")
	if len(via) > 20 {
		return errors.New("too many invoice redirects")
	}
	previous := via[len(via)-1].URL
	if req.URL.User != nil || (req.URL.Scheme != "https" && req.URL.Scheme != "http") ||
		(previous.Scheme == "https" && req.URL.Scheme != "https") {
		return errors.New("unsafe invoice redirect")
	}
	sameOrigin := func(a, b *url.URL) bool {
		port := func(u *url.URL) string {
			if p := u.Port(); p != "" {
				return p
			}
			if u.Scheme == "https" {
				return "443"
			}
			return "80"
		}
		return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
	}
	for _, prior := range via {
		if !sameOrigin(req.URL, prior.URL) {
			req.Header.Del("Authorization")
			req.Header.Del("Cookie")
			break
		}
	}
	return nil
}

func (c *Client) download(ctx context.Context, path string, mode downloadMode) (io.ReadCloser, error) {
	if err := config.ValidateHost(c.Config.Host); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return nil, errors.New("invalid API path")
	}
	child, cancel := context.WithCancel(ctx)
	idle := c.HTTP.Timeout
	if idle == 0 {
		idle = 30 * time.Second
	}
	timer := time.AfterFunc(idle, cancel)
	finish := func() {}
	fail := func(err error) (io.ReadCloser, error) { timer.Stop(); cancel(); finish(); return nil, err }
	req, err := http.NewRequestWithContext(child, http.MethodGet, c.Config.Host+path, nil)
	if err != nil {
		return fail(errors.New("could not construct API request"))
	}
	req.Header.Set("Accept-Encoding", "identity")
	compressed := mode == decodedDownload || mode == invoiceDownload
	if compressed {
		req.Header.Set("Accept-Encoding", "zstd, gzip")
	}
	req.Header.Set("User-Agent", c.UserAgent)
	if c.Config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Config.Token)
	}
	var timing *requestTiming
	if c.Timings != nil {
		timing = newRequestTiming()
		req = req.WithContext(httptrace.WithClientTrace(child, timing.hooks()))
		finish = func() { timing.mark("body_read"); timing.finish(c.Timings) }
	}
	transport := *c.HTTP
	transport.Timeout = 0
	transport.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	fromStorage := false
	switch mode {
	case invoiceDownload:
		transport.CheckRedirect = invoiceRedirect
		transport.Jar = nil
	case artifactDownload:
		req.Header.Set("Prefer", "signed-download")
		transport.Jar = nil
		transport.CheckRedirect = func(next *http.Request, via []*http.Request) error {
			if len(via) != 1 || next.Response.StatusCode != http.StatusTemporaryRedirect ||
				next.URL.Scheme != "https" || next.URL.Hostname() == "" || next.URL.User != nil || next.URL.Fragment != "" {
				return errArtifactRedirectRefused
			}
			// A signed URL authorizes the fetch by itself, even on the API origin.
			next.Header = http.Header{"Accept-Encoding": {"identity"}, "User-Agent": {c.UserAgent}}
			timer.Reset(idle)
			fromStorage = true
			if timing != nil {
				// Events before this mark belong to the API request, later ones to storage.
				timing.mark("redirect")
			}
			return nil
		}
	}

	resp, err := transport.Do(req) //nolint:bodyclose // Ownership transfers to downloadBody; errors close it below.
	if timing != nil {
		timing.response(resp)
	}
	if c.Trace != nil {
		status := "connect error"
		if resp != nil {
			status = fmt.Sprint(resp.StatusCode)
		}
		target := c.Config.Host + path
		if fromStorage {
			_, _ = fmt.Fprintf(c.Trace, "  → GET %s [%d]\n", target, http.StatusTemporaryRedirect)
			target = "artifact storage"
		}
		_, _ = fmt.Fprintf(c.Trace, "  → GET %s [%s]\n", target, status)
	}
	if err != nil {
		if ctx.Err() != nil {
			return fail(ctx.Err())
		}
		if errors.Is(err, errArtifactRedirectRefused) {
			// net/http wraps policy errors with the redirect URL, which may be signed.
			return fail(errArtifactRedirectRefused)
		}
		return fail(&DownloadError{})
	}
	timer.Reset(idle)
	if fromStorage && resp.StatusCode != http.StatusOK {
		// Storage diagnostics may contain the signed URL or its query parameters.
		_ = resp.Body.Close()
		return fail(fmt.Errorf("artifact storage returned HTTP %d", resp.StatusCode))
	}
	body := &downloadBody{source: resp.Body, body: resp.Body, ctx: ctx, cancel: cancel, timer: timer, idle: idle, finish: finish}
	// Python requires identity so decompression cannot buffer an unbounded chunk
	// before the caller enforces the recorded artifact size.
	encoding := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding")))
	if !compressed && encoding != "" && encoding != "identity" {
		_ = body.Close()
		return nil, &DownloadError{}
	}
	if compressed {
		var decoded io.Reader
		var closeDecoder func()
		switch encoding {
		case "gzip":
			reader, err := gzip.NewReader(body)
			if err != nil {
				_ = body.Close()
				return nil, &DownloadError{}
			}
			decoded, closeDecoder = reader, func() { _ = reader.Close() }
		case "zstd":
			reader, err := zstd.NewReader(body, zstd.WithDecoderMaxMemory(64<<20))
			if err != nil {
				_ = body.Close()
				return nil, &DownloadError{}
			}
			decoded, closeDecoder = reader, reader.Close
		case "", "identity":
		default:
			_ = body.Close()
			return nil, &DownloadError{}
		}
		if decoded != nil {
			// The inner reader refreshes the idle timer on compressed wire progress;
			// the outer reader translates decoder failures and owns final cleanup.
			body = &downloadBody{source: decoded, body: resp.Body, decoderClose: closeDecoder, ctx: ctx, cancel: cancel, timer: timer, idle: idle, finish: finish}
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = body.Close() }()
		const limit = 64 << 10
		data, readErr := io.ReadAll(io.LimitReader(body, limit+1))
		if readErr != nil {
			return nil, readErr
		}
		var payload map[string]any
		if len(data) <= limit {
			_ = json.Unmarshal(data, &payload)
		}
		return nil, &HTTPError{Path: path, Status: resp.StatusCode, Detail: errorDetail(payload["detail"]), RetryAfter: resp.Header.Get("Retry-After"), Payload: payload}
	}
	return body, nil
}
