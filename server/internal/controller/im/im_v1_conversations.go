package im

import (
	"context"
	v1 "server/api/im/v1"
	"server/internal/service"
)

func (c *ControllerV1) Conversations(ctx context.Context, req *v1.ConversationsReq) (*v1.ConversationsRes, error) {
	return service.Im().Conversations(ctx, req)
}
