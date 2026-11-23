package config

import (
	"context"
	"encoding/json"
	v1 "server/api/config/v1"
	"server/internal/logic/configcenter"
	"server/internal/service"
)

type sConfig struct{}

func init() { service.RegisterConfig(&sConfig{}) }
func (s *sConfig) Bootstrap(ctx context.Context, _ *v1.BootstrapReq) (*v1.BootstrapRes, error) {
	rows, e := configcenter.All(ctx, true)
	if e != nil {
		return nil, e
	}
	m := map[string]json.RawMessage{}
	for _, r := range rows {
		m[r.Key] = r.Value
	}
	out := &v1.BootstrapRes{}
	targets := map[string]any{
		"app.vxAuthority": &out.Switches.VxAuthority, "app.chatAuthority": &out.Switches.ChatAuthority, "app.videoAuthority": &out.Switches.VideoAuthority, "app.dynamicAuthority": &out.Switches.DynamicAuthority, "app.filterAuthority": &out.Switches.FilterAuthority, "app.visitorAuthority": &out.Switches.VisitorAuthority, "app.harmonyAliPay": &out.Switches.HarmonyAliPay,
		"sys.version": &out.LatestVersion, "app.notice": &out.Notice, "app.videoFileSize": &out.VideoMaxMB, "app.user.portrait": &out.PortraitTags, "app.user.occupation": &out.Occupations, "sys.userAgreement": &out.UserAgreement, "sys.privacyPolicy": &out.PrivacyPolicy, "sys.icp": &out.ICP, "app.payChannel": &out.PayChannel, "app.customerServiceUserId": &out.CustomerServiceUserID,
	}
	for key, target := range targets {
		if e = json.Unmarshal(m[key], target); e != nil {
			return nil, e
		}
	}
	return out, nil
}
