package config

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"server/api/config/v1"
)

func (c *ControllerV1) Bootstrap(ctx context.Context, req *v1.BootstrapReq) (res *v1.BootstrapRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
