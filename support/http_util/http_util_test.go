package http_util_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	current "github.com/liangzhaoliang95/xz-go-helper/support/http_util"
	legacy "github.com/liangzhaoliang95/xz-go-helper/support/util/http_util"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type checkedReader struct {
	ctx context.Context
	io.Reader
}

func (r checkedReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}

func TestTimeoutCoversBodyAndIsReleased(t *testing.T) {
	old := http.DefaultClient
	defer func() { http.DefaultClient = old }()
	for name, get := range map[string]func(string) ([]byte, error){
		"current":  func(url string) ([]byte, error) { return current.Get(url) },
		"legacy":   func(url string) ([]byte, error) { return legacy.Get(url) },
		"simple":   legacy.HttpGet,
		"download": func(url string) ([]byte, error) { b, _, err := legacy.Down2Memory(url); return b, err },
	} {
		t.Run(name, func(t *testing.T) {
			var ctx context.Context
			http.DefaultClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				ctx = r.Context()
				if _, ok := ctx.Deadline(); !ok {
					t.Error("missing deadline")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(checkedReader{ctx, strings.NewReader("ok")})}, nil
			})}
			b, err := get("https://example.test")
			if err != nil || string(b) != "ok" {
				t.Fatalf("body=%q err=%v", b, err)
			}
			if ctx.Err() != context.Canceled {
				t.Fatal("request context still active after reading")
			}
		})
	}
}

func TestDownloadVerifiesTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer server.Close()
	if _, _, err := current.Down2Memory(server.URL); err == nil {
		t.Fatal("accepted untrusted certificate")
	}
}

func TestDownloadHeaderAndMediaType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Download") != "yes" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.URL.Path == "/json" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Write([]byte("{}"))
			return
		}
		w.Header().Set("Content-Type", "application/pdf; version=1.7")
		w.Write([]byte("first"))
		w.(http.Flusher).Flush()
		w.Write([]byte("second"))
	}))
	defer server.Close()
	for name, download := range map[string]func(string) ([]byte, string, error){
		"current": func(url string) ([]byte, string, error) {
			return current.Down2Memory(url, current.SetHeader("X-Download", "yes"))
		},
		"legacy": func(url string) ([]byte, string, error) {
			return legacy.Down2Memory(url, legacy.SetHeader("X-Download", "yes"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			body, suffix, err := download(server.URL)
			if err != nil || string(body) != "firstsecond" || suffix != ".pdf" {
				t.Fatalf("body=%q suffix=%q err=%v", body, suffix, err)
			}
		})
	}
	if _, _, err := current.Down2Memory(server.URL+"/json", current.SetHeader("X-Download", "yes")); err == nil {
		t.Fatal("accepted JSON error payload as file")
	}
}
