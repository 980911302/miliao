package configcenter

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"strings"
)

func entry(r entity.SysConfigs) shared.ConfigEntry {
	return shared.ConfigEntry{Key: r.Key, Value: json.RawMessage(r.Value), Description: r.Description, Public: r.IsPublic, Revision: r.Revision}
}
func cacheKey(key string, rev int64) string { return fmt.Sprintf("miliao:config:%s:%d", key, rev) }

// Get checks the committed database revision before reading an immutable Redis
// cache entry. No process-local cache can retain a stale switch after an update.
func Get(ctx context.Context, key string) (json.RawMessage, error) {
	row, e := dao.SysConfigs.Ctx(ctx).Fields("revision").Where("key", key).One()
	if e != nil {
		return nil, e
	}
	if len(row) == 0 {
		return nil, gerror.NewCode(consts.ErrConfigKeyNotFound)
	}
	rev := row["revision"].Int64()
	cached, e := g.Redis().Do(ctx, "GET", cacheKey(key, rev))
	if e == nil && !cached.IsNil() && json.Valid(cached.Bytes()) {
		return json.RawMessage(cached.Bytes()), nil
	}
	var r *entity.SysConfigs
	if e = dao.SysConfigs.Ctx(ctx).Where("key", key).Scan(&r); e != nil {
		return nil, e
	}
	if r == nil {
		return nil, gerror.NewCode(consts.ErrConfigKeyNotFound)
	}
	_, _ = g.Redis().Do(ctx, "SET", cacheKey(key, r.Revision), r.Value, "EX", 3600)
	return json.RawMessage(r.Value), nil
}
func All(ctx context.Context, public bool) ([]shared.ConfigEntry, error) {
	m := dao.SysConfigs.Ctx(ctx).Order("key")
	if public {
		m = m.Where("is_public", true)
	}
	var rows []entity.SysConfigs
	if e := m.Scan(&rows); e != nil {
		return nil, e
	}
	out := make([]shared.ConfigEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, entry(r))
	}
	return out, nil
}
func Validate(key string, raw json.RawMessage) error {
	bad := func() error { return gerror.NewCode(consts.ErrInvalidParam) }
	if !json.Valid(raw) || string(raw) == "null" {
		return bad()
	}
	switch key {
	case "app.vxAuthority", "app.chatAuthority", "app.videoAuthority", "app.dynamicAuthority", "app.filterAuthority", "app.visitorAuthority", "app.harmonyAliPay", "app.femaleWechatVerify":
		var b bool
		if e := json.Unmarshal(raw, &b); e != nil {
			return bad()
		}
	case "app.user.score", "app.videoFileSize", "app.customerServiceUserId":
		var n int64
		if e := json.Unmarshal(raw, &n); e != nil {
			return bad()
		}
		if n < 0 {
			return bad()
		}
		if key == "app.user.score" && n > 100 {
			return bad()
		}
		if key == "app.videoFileSize" && (n < 1 || n > 1024) {
			return bad()
		}
	case "app.user.portrait", "app.user.occupation":
		var a []string
		if e := json.Unmarshal(raw, &a); e != nil || a == nil || len(a) > 500 {
			return bad()
		}
		for _, s := range a {
			if len([]rune(s)) > 64 || strings.TrimSpace(s) == "" {
				return bad()
			}
		}
	case "app.smsTemplate":
		var s struct {
			SignName     string `json:"signName"`
			TemplateCode string `json:"templateCode"`
		}
		if e := json.Unmarshal(raw, &s); e != nil || len(s.SignName) > 100 || len(s.TemplateCode) > 100 {
			return bad()
		}
	case "app.payChannel", "sys.version", "app.keywordFiltering", "app.notice", "sys.userAgreement", "sys.privacyPolicy", "sys.icp":
		var s string
		if e := json.Unmarshal(raw, &s); e != nil || len(s) > 100000 {
			return bad()
		}
		if key == "app.payChannel" && s != "huawei_iap" && s != "alipay" {
			return bad()
		}
		if key == "sys.version" && len(s) == 0 {
			return bad()
		}
	default:
		return gerror.NewCode(consts.ErrConfigKeyNotFound)
	}
	return nil
}
func Update(ctx context.Context, key string, raw json.RawMessage, rev int64) (shared.ConfigEntry, error) {
	if e := Validate(key, raw); e != nil {
		return shared.ConfigEntry{}, e
	}
	var result shared.ConfigEntry
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		rows, e := tx.GetAll(`UPDATE sys_configs SET value=$1::jsonb,revision=revision+1,updated_at=now(),updated_by=$2 WHERE key=$3 AND revision=$4 RETURNING *`, string(raw), identity.From(ctx).ID, key, rev)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return gerror.NewCode(consts.ErrConfigConflict)
		}
		var r entity.SysConfigs
		if e = rows[0].Struct(&r); e != nil {
			return e
		}
		result = entry(r)
		_, e = tx.Exec(`INSERT INTO admin_audit_logs(admin_id,action,resource,detail) VALUES($1,'config.update',$2,$3::jsonb)`, identity.From(ctx).ID, key, string(raw))
		if e != nil {
			return e
		}
		// Keep the legacy boolean and the explicit channel dictionary consistent.
		if key == "app.harmonyAliPay" || key == "app.payChannel" {
			other := "app.payChannel"
			value := `"huawei_iap"`
			if key == "app.harmonyAliPay" {
				if string(raw) == "true" {
					value = `"alipay"`
				}
			} else {
				other = "app.harmonyAliPay"
				value = "false"
				if string(raw) == `"alipay"` {
					value = "true"
				}
			}
			_, e = tx.Exec(`UPDATE sys_configs SET value=$1::jsonb,revision=revision+1,updated_at=now(),updated_by=$2 WHERE key=$3`, value, identity.From(ctx).ID, other)
		}
		return e
	})
	if err != nil {
		return result, err
	}
	_, _ = g.Redis().Do(ctx, "SET", cacheKey(key, result.Revision), string(result.Value), "EX", 3600)
	return result, nil
}
func Decode[T any](ctx context.Context, key string) (T, error) {
	var out T
	raw, e := Get(ctx, key)
	if e != nil {
		return out, e
	}
	e = json.Unmarshal(raw, &out)
	return out, e
}

func FilterText(ctx context.Context, text string) (string, error) {
	words, e := Decode[string](ctx, "app.keywordFiltering")
	if e != nil {
		return "", e
	}
	return providers.Filter(text, words), nil
}
