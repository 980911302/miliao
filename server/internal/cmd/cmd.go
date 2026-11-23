package cmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"server/internal/controller/config"
	"server/internal/controller/health"
	"server/internal/pkg/response"
)

var (
	Main = &gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start miliao http/ws server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := NewServer()
			s.Run()
			return nil
		},
	}

	OpenAPI = &gcmd.Command{
		Name:  "openapi",
		Usage: "openapi",
		Brief: "export OpenAPI 3.0 contract to contracts/openapi.json",
		Func: func(ctx context.Context, parser *gcmd.Parser) error {
			outPath := filepath.Clean("../contracts/openapi.json")
			if arg := parser.GetOpt("out").String(); arg != "" {
				outPath = arg
			}
			s := NewServer()
			s.SetPort(0)
			// 触发路由与 OpenAPI 构建（随机空闲端口瞬时启动后立即关闭）
			if err := s.Start(); err != nil {
				return err
			}
			defer func() { _ = s.Shutdown() }()

			raw, err := json.MarshalIndent(s.GetOpenApi(), "", "  ")
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				return err
			}
			return os.WriteFile(outPath, append(raw, '\n'), 0o644)
		},
	}
)

func init() {
	if err := Main.AddCommand(OpenAPI); err != nil {
		panic(err)
	}
}

// NewServer 统一装配路由分组、响应信封与 OpenAPI 信息。
func NewServer() *ghttp.Server {
	s := g.Server()
	oai := s.GetOpenApi()
	oai.Info.Title = "觅聊（MiLiao）后端 API 契约"
	oai.Info.Version = "v1.0.0"
	oai.Info.Description = "HarmonyOS 原生端与管理后台共用契约规范（GoFrame v2）"

	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(response.MiddlewareHandlerResponse)
		group.Bind(
			health.NewV1(),
			config.NewV1(),
		)
	})
	return s
}
