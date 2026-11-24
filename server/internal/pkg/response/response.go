package response

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	"server/internal/consts"
)

// Envelope 是全站统一的 HTTP JSON 响应格式。
type Envelope struct {
	Code      int    `json:"code" dc:"业务状态码，0 表示成功"`
	Message   string `json:"message" dc:"提示信息"`
	Data      any    `json:"data" dc:"响应数据"`
	RequestID string `json:"requestId" dc:"链路请求 ID"`
}

// MiddlewareHandlerResponse 统一封装成功与错误响应，避免接口格式漂移。
func MiddlewareHandlerResponse(r *ghttp.Request) {
	r.Middleware.Next()

	if r.URL.Path == "/callback/v1/alipay" {
		r.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.GetError() == nil && (r.Response.Status == 0 || r.Response.Status == http.StatusOK) {
			r.Response.Write("success")
		} else {
			r.Response.WriteHeader(http.StatusOK)
			r.Response.Write("fail")
		}
		return
	}

	if r.URL.Path == "/app/v1/im/ws" && r.GetError() == nil {
		return
	}

	// 若响应体已有内容或为 WebSocket/流式响应，不再覆写。
	if r.Response.BufferLength() > 0 || r.IsFileRequest() {
		return
	}

	var (
		err  = r.GetError()
		res  = r.GetHandlerResponse()
		code = gerror.Code(err)
		msg  = "ok"
	)

	if err != nil {
		if code == gcode.CodeValidationFailed || code == gcode.CodeInvalidParameter || code == gcode.CodeMissingParameter {
			code = consts.ErrInvalidParam
		}
		if code == gcode.CodeNil || code.Code() < 10000 {
			code = consts.ErrInternal
		}
		msg = code.Message()
		if r.Response.Status == 0 || r.Response.Status == http.StatusOK {
			r.Response.WriteHeader(http.StatusOK)
		}
	} else {
		if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
			switch r.Response.Status {
			case http.StatusNotFound:
				code = consts.ErrNotFound
				msg = consts.ErrNotFound.Message()
			case http.StatusForbidden:
				code = consts.ErrForbidden
				msg = consts.ErrForbidden.Message()
			default:
				code = gcode.New(r.Response.Status, http.StatusText(r.Response.Status), nil)
				msg = http.StatusText(r.Response.Status)
			}
		} else {
			code = consts.CodeOK
		}
	}

	r.Response.WriteJson(Envelope{
		Code:      code.Code(),
		Message:   msg,
		Data:      res,
		RequestID: gctx.CtxId(r.Context()),
	})
}
