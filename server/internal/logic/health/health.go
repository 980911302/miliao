package health

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/health/v1"
	"server/internal/service"
)

type sHealth struct{}

func init() {
	service.RegisterHealth(&sHealth{})
}

func (s *sHealth) Health(ctx context.Context, _ *v1.HealthReq) (*v1.HealthRes, error) {
	res := &v1.HealthRes{
		Status:   "ok",
		Postgres: "ok",
		Redis:    "ok",
	}
	if err := g.DB().PingMaster(); err != nil {
		res.Postgres = "error"
		res.Status = "degraded"
	}
	if _, err := g.Redis().Do(ctx, "PING"); err != nil {
		res.Redis = "error"
		res.Status = "degraded"
	}
	return res, nil
}
