package v1

import "github.com/gogf/gf/v2/frame/g"

type HealthReq struct {
	g.Meta `path:"/app/v1/public/health" method:"get" tags:"System" summary:"服务健康检查"`
}

type HealthRes struct {
	Status   string `json:"status" dc:"服务状态 ok/degraded"`
	Postgres string `json:"postgres" dc:"PostgreSQL 连接状态"`
	Redis    string `json:"redis" dc:"Redis 连接状态"`
}
