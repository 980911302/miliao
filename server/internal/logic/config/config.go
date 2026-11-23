package config

import (
	"context"

	v1 "server/api/config/v1"
	"server/internal/service"
)

type sConfig struct{}

func init() {
	service.RegisterConfig(&sConfig{})
}

// Bootstrap 返回默认兜底的热更新配置骨架；Task 02/15 接入数据库/Redis 配置表后由此读取实时热值。
func (s *sConfig) Bootstrap(_ context.Context, _ *v1.BootstrapReq) (*v1.BootstrapRes, error) {
	return &v1.BootstrapRes{
		Switches: v1.FeatureSwitches{
			VxAuthority:      false,
			ChatAuthority:    false,
			VideoAuthority:   false,
			DynamicAuthority: false,
			FilterAuthority:  false,
			VisitorAuthority: false,
			HarmonyAliPay:    false,
		},
		LatestVersion: "1.0.0",
		Notice:        "欢迎来到觅聊，请真实社交、文明交友。",
		VideoMaxMB:    50,
		PortraitTags:  []string{"旅行控", "电影迷", "美食家", "运动健身", "摄影"},
		Occupations:   []string{"互联网/IT", "金融/财经", "教育/培训", "设计/创意", "自由职业"},
		UserAgreement: "https://example.com/legal/user-agreement",
		PrivacyPolicy: "https://example.com/legal/privacy-policy",
	}, nil
}
