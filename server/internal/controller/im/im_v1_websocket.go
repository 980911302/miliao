package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) Websocket(ctx context.Context, req *v1.WebsocketReq) (*v1.WebsocketRes, error) {
	return service.Im().Websocket(ctx, req)
}
