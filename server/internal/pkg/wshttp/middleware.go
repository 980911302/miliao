package wshttp

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gorilla/websocket"

	"server/internal/consts"
	"server/internal/logic/im"
	"server/internal/pkg/identity"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     func(_ *http.Request) bool { return true },
}

// Middleware upgrades authenticated GET /app/v1/im/ws requests without letting
// business logic depend on *ghttp.Request.
func Middleware(r *ghttp.Request) {
	if r.URL.Path != "/app/v1/im/ws" {
		r.Middleware.Next()
		return
	}
	conn, err := upgrader.Upgrade(r.Response.Writer, r.Request, nil)
	if err != nil {
		r.SetError(gerror.NewCode(consts.ErrInvalidParam))
		return
	}
	im.DefaultHub.ServeConn(r.Context(), identity.From(r.Context()), conn)
}
