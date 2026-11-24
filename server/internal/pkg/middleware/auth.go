package middleware

import (
	"net"
	"os"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"server/internal/consts"
	"server/internal/logic/access"
	"server/internal/pkg/identity"
)

func clientIP(r *ghttp.Request) string {
	if os.Getenv("TRUST_PROXY_HEADERS") == "true" {
		if xff := strings.TrimSpace(r.GetHeader("X-Forwarded-For")); xff != "" {
			first := strings.TrimSpace(strings.Split(xff, ",")[0])
			if net.ParseIP(first) != nil {
				return first
			}
		}
		if xri := strings.TrimSpace(r.GetHeader("X-Real-IP")); xri != "" && net.ParseIP(xri) != nil {
			return xri
		}
	}
	ip := r.GetRemoteIp()
	if host, _, err := net.SplitHostPort(ip); err == nil {
		return host
	}
	return ip
}

// Auth is a transport adapter; all authorization decisions live in logic/access.
func Auth(r *ghttp.Request) {
	ip := clientIP(r)
	r.SetCtx(identity.WithClientIP(r.Context(), ip))

	path := r.URL.Path
	if path == "/callback/v1/alipay" {
		if form := r.GetFormMapStrStr(); len(form) > 0 {
			r.SetCtx(identity.WithCallbackForm(r.Context(), form))
		}
		r.Middleware.Next()
		return
	}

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
		if err := access.PublicGuard(r.Context(), device, ip); err != nil {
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
		p.ClientIP = ip
		r.SetCtx(identity.With(r.Context(), p))
		if aud == "app" {
			access.TouchAppActivity(r.Context(), p.ID, ip)
		}
	}
	r.Middleware.Next()
}
