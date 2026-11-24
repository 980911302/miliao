package cmd

import (
	"context"
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/goai"
	"github.com/gogf/gf/v2/os/gcmd"

	"server/internal/controller/admin"
	"server/internal/controller/auth"
	"server/internal/controller/blacklist"
	"server/internal/controller/config"
	"server/internal/controller/discovery"
	"server/internal/controller/im"
	"server/internal/controller/invitation"
	"server/internal/controller/location"
	"server/internal/controller/media"
	"server/internal/controller/moment"
	"server/internal/controller/pay"
	"server/internal/controller/report"
	"server/internal/controller/user"
	"server/internal/controller/verify"
	"server/internal/controller/vip"

	"server/internal/controller/health"
	"server/internal/logic/access"
	userlogic "server/internal/logic/user"
	"server/internal/pkg/middleware"
	"server/internal/pkg/response"
	"server/internal/pkg/wshttp"
)

var (
	Main = &gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start miliao http/ws server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := NewServer()
			userlogic.RegisterDailyQuotaCron(ctx)
			if err := s.Start(); err != nil {
				return err
			}
			FinalizeOpenAPI(s.GetOpenApi())
			ghttp.Wait()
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
			s.SetOpenApiPath("/api.json")
			// 触发路由与 OpenAPI 构建（随机空闲端口瞬时启动后立即关闭）
			if err := s.Start(); err != nil {
				return err
			}
			defer func() { _ = s.Shutdown() }()

			FinalizeOpenAPI(s.GetOpenApi())
			raw, err := MarshalContract(s.GetOpenApi())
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

var AdminInit = &gcmd.Command{
	Name: "admin-init", Brief: "initialize an admin using MILIAO_ADMIN_USERNAME and MILIAO_ADMIN_PASSWORD",
	Func: func(ctx context.Context, _ *gcmd.Parser) error {
		return access.InitializeAdmin(ctx, os.Getenv("MILIAO_ADMIN_USERNAME"), os.Getenv("MILIAO_ADMIN_PASSWORD"))
	},
}

func init() {
	if err := Main.AddCommand(AdminInit); err != nil {
		panic(err)
	}
	if err := Main.AddCommand(OpenAPI); err != nil {
		panic(err)
	}
}

// NewServer 统一装配路由分组、响应信封与 OpenAPI 信息。
func NewServer(name ...any) *ghttp.Server {
	s := g.Server(name...)
	oai := s.GetOpenApi()
	oai.Components.SecuritySchemes = goai.SecuritySchemes{
		"AppJWT":   {Value: &goai.SecurityScheme{Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "独立App JWT，aud=app"}},
		"AdminJWT": {Value: &goai.SecurityScheme{Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "独立Admin JWT，aud=admin，逐请求RBAC校验"}},
	}
	oai.Info.Title = "觅聊（MiLiao）后端 API 契约"
	oai.Config.CommonResponse = response.Envelope{}
	oai.Config.CommonResponseDataField = "Data"
	s.SetDumpRouterMap(false)
	oai.Info.Version = "v1.0.0"
	oai.Info.Description = "HarmonyOS 原生端与管理后台共用契约规范（GoFrame v2）"

	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(response.MiddlewareHandlerResponse, middleware.Auth, wshttp.Middleware)
		group.Bind(
			health.NewV1(),
			config.NewV1(),
			auth.NewV1(),
			user.NewV1(),
			verify.NewV1(),
			location.NewV1(),
			discovery.NewV1(),
			moment.NewV1(),
			invitation.NewV1(),
			vip.NewV1(),
			pay.NewV1(),
			im.NewV1(),
			blacklist.NewV1(),
			report.NewV1(),
			media.NewV1(),
			admin.NewV1(),
		)
	})
	return s
}
