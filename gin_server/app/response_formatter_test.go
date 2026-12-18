package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/liangzhaoliang95/xz-go-helper/support/gin_extend/kratosmw"
)

func TestResponseFormatter(t *testing.T) {
	router := gin.New()
	router.Use(kratosmw.Middlewares(), Begin, Recovery, EndJSON)
	ok := func(c *gin.Context) { SetOk(c, "ok") }
	router.GET("/default", ok)
	custom := router.Group("/custom", WithResponseFormatter(func(r *HttpResponse) any {
		return gin.H{"result": r.Obj, "message": r.ErrMsg}
	}))
	custom.GET("/ok", ok)
	custom.GET("/fail", func(c *gin.Context) { panic(NewHttpError(ErrBadParam, "invalid")) })
	custom.GET("/manual", func(c *gin.Context) { c.String(400, "manual") })
	custom.GET("/written", func(c *gin.Context) { c.String(200, "done"); panic(NewHttpError(ErrInner, "late")) })
	for _, tc := range []struct{ path, field, want string }{
		{"/default", "obj", "ok"},
		{"/custom/ok", "result", "ok"},
		{"/custom/fail", "message", "参数错误:invalid"},
		{"/custom/manual", "", "manual"},
		{"/custom/written", "", "done"},
		{"/custom/upgrade", "", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", tc.path, nil)
			if tc.path == "/custom/upgrade" {
				req.URL.Path = "/custom/ok"
				req.Header.Set("Upgrade", "WebSocket")
			}
			router.ServeHTTP(w, req)
			if tc.field == "" {
				if w.Body.String() != tc.want {
					t.Errorf("unexpected body: %q", w.Body.String())
				}
				return
			}
			var result map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result[tc.field] != tc.want {
				t.Errorf("body %s, err %v", w.Body, err)
			}
		})
	}
}
