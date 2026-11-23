package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"server/internal/consts"
	"server/internal/logic/access"
	"server/internal/pkg/identity"
	"strings"
)

// Auth is a transport adapter; all authorization decisions live in logic/access.
func Auth(r *ghttp.Request) {
	path := r.URL.Path
	public := strings.HasPrefix(path, "/app/v1/public/") || path == "/admin/v1/public/login"
	if public {
		device := r.Get("deviceId").String()
		headerDevice := r.GetHeader("X-Device-ID")
		if device != "" && headerDevice != "" && device != headerDevice {
			r.SetError(gerror.NewCode(consts.ErrInvalidParam))
			return
		}
		if device == "" {
			device = headerDevice
		}
		if err := access.PublicGuard(r.Context(), device, r.GetRemoteIp()); err != nil {
			r.SetError(err)
			return
		}
	} else if strings.HasPrefix(path, "/app/v1/") || strings.HasPrefix(path, "/admin/v1/") {
		aud := "app"
		if strings.HasPrefix(path, "/admin/v1/") {
			aud = "admin"
		}
		raw := strings.TrimPrefix(r.GetHeader("Authorization"), "Bearer ")
		if path == "/app/v1/im/ws" && raw == "" {
			raw = r.GetQuery("token").String()
		}
		permission := r.Method + " " + r.Router.Uri
		p, err := access.Authenticate(r.Context(), raw, aud, permission)
		if err != nil {
			r.SetError(err)
			return
		}
		r.SetCtx(identity.With(r.Context(), p))
	}
	r.Middleware.Next()
}
