package workwechat

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClient(t *testing.T) {
	c := NewClient("corp", "agent", "a&b")
	c.httpClient.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		var response string
		switch r.URL.Path {
		case "/cgi-bin/gettoken":
			if r.URL.Query().Get("corpsecret") != "a&b" {
				t.Error("secret encoded incorrectly")
			}
			response = `{"errcode":0,"access_token":"test+token"}`
		case "/cgi-bin/auth/getuserdetail":
			b, err := io.ReadAll(r.Body)
			if err != nil || r.Method != "POST" || r.URL.Query().Get("access_token") != "test+token" || string(b) != `{"user_ticket":"ticket"}` {
				t.Error("unexpected request")
			}
			response = `{"userid":"user"}`
		default:
			response = `{"errcode":40001,"errmsg":"invalid"}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	token, err := c.GetAccessToken()
	if err != nil || token != "test+token" {
		t.Fatal(err)
	}
	user, err := c.AuthGetUserDetail(token, "ticket")
	if err != nil || user.UserID != "user" {
		t.Fatal(err)
	}
	if _, err := c.GetUserInfo(token, "code"); err == nil {
		t.Fatal("expected API error")
	}
	c.httpClient.Transport = transportFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("offline") })
	if _, err := c.GetAccessToken(); err == nil || strings.Contains(err.Error(), "corpsecret") {
		t.Fatalf("unexpected error: %v", err)
	}
}
