package commands

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
)

func TestArtifactCancellationPreservesFile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("partial"))
		w.(http.Flusher).Flush()
		cancel()
		<-r.Context().Done()
	}))
	defer server.Close()
	destination := filepath.Join(t.TempDir(), "artifact.zip")
	if err := os.WriteFile(destination, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	row := map[string]any{"state": "complete", "size_bytes": json.Number("100"), "digest_sha256": strings.Repeat("0", 64), "file_name": "artifact.zip"}
	api := client.New(config.Config{Host: server.URL}, server.Client(), "test")
	_, err := downloadArtifact(ctx, api, "/download", row, destination)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	data, err := os.ReadFile(destination)
	if err != nil || string(data) != "existing" {
		t.Fatal(string(data), err)
	}
	entries, err := os.ReadDir(filepath.Dir(destination))
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}

func TestArtifactDownloadLargerThanJSONLimit(t *testing.T) {
	content := strings.Repeat("artifact", (17<<20)/8)
	sum := sha256.Sum256([]byte(content))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, content) }))
	defer server.Close()
	row := map[string]any{"state": "complete", "size_bytes": json.Number("17825792"), "digest_sha256": hex.EncodeToString(sum[:]), "file_name": "large.zip"}
	api := client.New(config.Config{Host: server.URL}, server.Client(), "test")
	destination, err := downloadArtifact(t.Context(), api, "/download", row, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(destination)
	if err != nil || info.Size() != int64(len(content)) {
		t.Fatal(info, err)
	}
}

func TestArtifactDownloadSignedRedirect(t *testing.T) {
	const payload = "artifact"
	digest := sha256.Sum256([]byte(payload))
	for _, tc := range []struct {
		name, body, wantError string
		status                int
	}{
		{"verified", payload, "", http.StatusOK},
		{"wrong-digest", "corrupt!", "verification failed", http.StatusOK},
		{"oversize", payload + "!", "exceeds its recorded size", http.StatusOK},
		{"expired", `{"detail":"private-storage-signature"}`, "403", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("signature") != "private-storage-signature" || r.Header.Get("Accept-Encoding") != "identity" {
					t.Error("storage request lost the signature or the identity encoding")
				}
				for _, h := range []string{"Authorization", "Cookie", "Referer", "Prefer"} {
					if r.Header.Get(h) != "" {
						t.Errorf("storage received %s", h)
					}
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer storage.Close()
			apiServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer fixture" || r.Header.Get("Prefer") != "signed-download" {
					t.Error("missing authenticated signed-download preference")
				}
				http.SetCookie(w, &http.Cookie{Name: "session", Value: "fixture", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
				http.Redirect(w, r, storage.URL+"/object?signature=private-storage-signature", http.StatusTemporaryRedirect)
			}))
			defer apiServer.Close()
			httpClient := apiServer.Client()
			jar, err := cookiejar.New(nil)
			if err != nil {
				t.Fatal(err)
			}
			httpClient.Jar = jar
			api := client.New(config.Config{Host: apiServer.URL, Token: "fixture"}, httpClient, "test")
			row := map[string]any{"state": "complete", "size_bytes": json.Number("8"), "digest_sha256": hex.EncodeToString(digest[:]), "file_name": "artifact.zip"}
			var trace strings.Builder
			api.Trace = &trace
			dir := t.TempDir()
			path, err := downloadArtifact(t.Context(), api, "/download", row, dir)
			wantTrace := "  → GET " + apiServer.URL + "/download [307]\n  → GET artifact storage [" + strconv.Itoa(tc.status) + "]\n"
			if trace.String() != wantTrace {
				t.Errorf("download trace = %q, want %q", trace.String(), wantTrace)
			}
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) || strings.Contains(err.Error(), "private-storage-signature") {
					t.Fatalf("unexpected error: %v", err)
				}
				if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
					t.Fatal("failed download left files", entries, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != payload {
				t.Fatalf("downloaded %q, err %v", data, err)
			}
		})
	}
}

func TestArtifactDownloadReportsRefusedRedirect(t *testing.T) {
	const id = "art-019a0000000070008000000000000001"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/"+id):
			_, _ = io.WriteString(w, `{"data":{"state":"complete","size_bytes":1,"file_name":"artifact","digest_sha256":"`+strings.Repeat("a", 64)+`"}}`)
		case strings.HasSuffix(r.URL.Path, "/"+id+"/download"):
			http.Redirect(w, r, "/storage?signature=private", http.StatusFound)
		default:
			t.Errorf("unexpected request to %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	d, out, stderr := testDeps(t)
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "fixture", Org: inspectionOrg, Repo: "rep-019a0000000070008000000000000002"}, nil
	}
	d.HTTP = server.Client()
	code := Execute(t.Context(), []string{"artifact", "download", id, "--path", t.TempDir()}, d)
	if code != 1 || out.Len() != 0 || stderr.String() != "Error: artifact download redirect refused\n" {
		t.Fatal(code, out, stderr)
	}
}

func TestArtifactGetPreservesOrderAndExactNumbers(t *testing.T) {
	d, out, stderr := testDeps(t)
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: "https://api.example.test", Token: "fixture", Org: inspectionOrg, Repo: "rep-019a0000000070008000000000000002"}, nil
	}
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("{\"data\":{\"z\":9007199254740993,\"a\":{\"last\":null,\"first\":true}}}")), Request: r}, nil
	})}
	code := Execute(t.Context(), []string{"artifact", "get", "art-019a0000000070008000000000000001"}, d)
	if code != 0 || out.String() != "z  9007199254740993\na  {'last': None, 'first': True}\n" {
		t.Fatal(code, out, stderr)
	}
}

func TestArtifactDirectoryDoesNotOverwrite(t *testing.T) {
	content := "replacement"
	sum := sha256.Sum256([]byte(content))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, content) }))
	defer server.Close()
	row := map[string]any{"state": "complete", "size_bytes": json.Number("11"), "digest_sha256": hex.EncodeToString(sum[:]), "file_name": ".envrc"}
	dir := t.TempDir()
	path := filepath.Join(dir, ".envrc")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	api := client.New(config.Config{Host: server.URL}, server.Client(), "test")
	if _, err := downloadArtifact(t.Context(), api, "/download", row, dir); err == nil {
		t.Fatal("server-selected filename overwrote existing file")
	}
	original, _ := os.ReadFile(path)
	if string(original) != "original" {
		t.Fatal("existing file modified")
	}
	if _, err := downloadArtifact(t.Context(), api, "/download", row, path); err != nil {
		t.Fatal(err)
	}
}

func TestArtifactDirectoryRefusesFileCreatedDuringDownload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "build.zip")
	content := "payload"
	sum := sha256.Sum256([]byte(content))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := os.WriteFile(path, []byte("concurrent"), 0600); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, content)
	}))
	defer server.Close()
	row := map[string]any{"state": "complete", "size_bytes": json.Number("7"), "digest_sha256": hex.EncodeToString(sum[:]), "file_name": "build.zip"}
	api := client.New(config.Config{Host: server.URL}, server.Client(), "test")
	if _, err := downloadArtifact(t.Context(), api, "/download", row, dir); err == nil {
		t.Fatal("replaced concurrently created file")
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "concurrent" {
		t.Fatal("concurrent destination lost")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("temporary artifact leaked")
	}
}
