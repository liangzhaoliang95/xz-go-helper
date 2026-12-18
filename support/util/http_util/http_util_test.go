package http_util

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInvalidRequestReturnsError(t *testing.T) {
	const invalid = "http://%zz"
	for name, call := range map[string]func() error{
		"request":  func() error { _, err := Get(invalid); return err },
		"download": func() error { _, _, err := Down2Memory(invalid); return err },
		"post":     func() error { _, err := HttpPost(invalid, ApplicationJSON, nil); return err },
		"get":      func() error { _, err := HttpGet(invalid); return err },
		"header":   func() error { _, _, err := HttpGetHeader(invalid, nil, nil); return err },
		"no response": func() error {
			_, _, _, err := HttpPostHeaderWithRespHeader("unsupported://example", nil, nil)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if call() == nil {
				t.Fatal("expected request error")
			}
		})
	}
}

func TestHTTPStatus(t *testing.T) {
	for _, status := range []int{201, 204, 300, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer server.Close()
			_, err := HttpPost(server.URL, ApplicationJSON, nil)
			if (err != nil) != (status >= 300) {
				t.Fatalf("status %d: %v", status, err)
			}
			if _, err := HttpGet(server.URL); (err != nil) != (status >= 300) {
				t.Fatalf("get status %d: %v", status, err)
			}
		})
	}
}

func TestReplaceSuffix(t *testing.T) {
	if got := replaceSuffix("report.txt", ".pdf"); got != "report.pdf" {
		t.Fatal(got)
	}
}

func TestHeaderPreservesErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", "value")
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte("conflict"))
	}))
	defer server.Close()
	body, header, status, err := HttpPostHeaderWithRespHeader(server.URL, nil, nil)
	if err == nil || body != "conflict" || header.Get("X-Test") != "value" || status != http.StatusConflict {
		t.Fatalf("%q %v %d %v", body, header, status, err)
	}
}
