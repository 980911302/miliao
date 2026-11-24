package domain

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
)

func IsMembershipActive(m entity.UserMemberships, now time.Time) bool {
	if m.IsPermanent {
		return true
	}
	return m.ExpiresAt != nil && m.ExpiresAt.Time.After(now)
}

// ActiveMemberships returns active VIP/SVIP flags plus both tier status snapshots.
func ActiveMemberships(ctx context.Context, userID int64) (vipActive, svipActive bool, items []shared.Membership, err error) {
	var rows []entity.UserMemberships
	if err = dao.UserMemberships.Ctx(ctx).Where("user_id", userID).Scan(&rows); err != nil {
		return false, false, nil, err
	}
	now := time.Now()
	byTier := map[string]entity.UserMemberships{}
	for _, r := range rows {
		byTier[r.Tier] = r
		if IsMembershipActive(r, now) {
			if r.Tier == "vip" {
				vipActive = true
			}
			if r.Tier == "svip" {
				svipActive = true
			}
		}
	}
	items = make([]shared.Membership, 0, 2)
	for _, tier := range []string{"vip", "svip"} {
		if r, ok := byTier[tier]; ok && IsMembershipActive(r, now) {
			var exp *int64
			if !r.IsPermanent && r.ExpiresAt != nil {
				ts := r.ExpiresAt.Unix()
				exp = &ts
			}
			items = append(items, shared.Membership{
				Tier:        tier,
				ExpiresAt:   exp,
				IsPermanent: r.IsPermanent,
			})
		}
	}
	return vipActive, svipActive, items, nil
}

// ComputeQuota computes today's stacked VIP+SVIP remaining quotas + female free chat remaining.
func ComputeQuota(ctx context.Context, userID int64, sex string) (shared.Quota, error) {
	vipActive, svipActive, _, err := ActiveMemberships(ctx, userID)
	if err != nil {
		return shared.Quota{}, err
	}
	var tiers []entity.VipTierConfigs
	if err = dao.VipTierConfigs.Ctx(ctx).Scan(&tiers); err != nil {
		return shared.Quota{}, err
	}
	var wechatCap, chatCap, videoCap int
	for _, t := range tiers {
		if (t.Tier == "vip" && vipActive) || (t.Tier == "svip" && svipActive) {
			wechatCap += t.WechatQuota
			chatCap += t.ChatQuota
			videoCap += t.VideoQuota
		}
	}
	var usage *entity.VipDailyUsage
	if err = dao.VipDailyUsage.Ctx(ctx).Where("user_id", userID).Where("usage_date", TodayShanghaiStr()).Scan(&usage); err != nil {
		return shared.Quota{}, err
	}
	var wechatUsed, chatUsed, videoUsed, femaleUsed int
	var wechatGranted, chatGranted, videoGranted int
	if usage != nil {
		wechatUsed, chatUsed, videoUsed, femaleUsed = usage.WechatUsed, usage.ChatUsed, usage.VideoUsed, usage.FemaleChatUsed
		wechatGranted, chatGranted, videoGranted = usage.WechatGranted, usage.ChatGranted, usage.VideoGranted
	}
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		return v
	}
	femaleRem := 0
	if sex == "female" {
		femaleRem = clamp(5 - femaleUsed)
	}
	return shared.Quota{
		WechatRemaining:     clamp(wechatCap + wechatGranted - wechatUsed),
		ChatRemaining:       clamp(chatCap + chatGranted - chatUsed),
		VideoRemaining:      clamp(videoCap + videoGranted - videoUsed),
		FemaleChatRemaining: femaleRem,
		ResetsAt:            NextMidnightShanghaiUnix(),
	}, nil
}

// FeatureEnabled reads the hot-config toggle for a paid feature action.
func FeatureEnabled(ctx context.Context, action string) (bool, error) {
	keyMap := map[string]string{
		"wechat":  "app.vxAuthority",
		"chat":    "app.chatAuthority",
		"video":   "app.videoAuthority",
		"dynamic": "app.dynamicAuthority",
		"filter":  "app.filterAuthority",
		"visitor": "app.visitorAuthority",
	}
	key, ok := keyMap[action]
	if !ok {
		return false, gerror.NewCode(consts.ErrInvalidParam)
	}
	return configcenter.Decode[bool](ctx, key)
}

// CheckPrivilege evaluates permission without deducting quota (pre-check).
func CheckPrivilege(ctx context.Context, userID int64, action string) (allowed, confirmationRequired bool, remaining int, rejectCode int, err error) {
	enabled, err := FeatureEnabled(ctx, action)
	if err != nil {
		return false, false, 0, 0, err
	}
	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", userID).Scan(&prof); err != nil {
		return false, false, 0, 0, err
	}
	sex := ""
	if prof != nil {
		sex = prof.Sex
	}
	quota, err := ComputeQuota(ctx, userID, sex)
	if err != nil {
		return false, false, 0, 0, err
	}
	vipActive, svipActive, _, err := ActiveMemberships(ctx, userID)
	if err != nil {
		return false, false, 0, 0, err
	}
	anyVIP := vipActive || svipActive

	if !enabled {
		switch action {
		case "wechat":
			return true, false, quota.WechatRemaining, 0, nil
		case "chat":
			return true, false, quota.ChatRemaining + quota.FemaleChatRemaining, 0, nil
		case "video":
			return true, false, quota.VideoRemaining, 0, nil
		default:
			return true, false, 0, 0, nil
		}
	}

	switch action {
	case "dynamic":
		if !anyVIP {
			return false, false, 0, consts.ErrDynamicVipRequired.Code(), nil
		}
		return true, false, 0, 0, nil
	case "filter":
		if !anyVIP {
			return false, false, 0, consts.ErrFilterVipRequired.Code(), nil
		}
		return true, false, 0, 0, nil
	case "visitor":
		if !anyVIP {
			return false, false, 0, consts.ErrVisitorVipRequired.Code(), nil
		}
		return true, false, 0, 0, nil
	case "wechat":
		if !anyVIP && quota.WechatRemaining <= 0 {
			return false, false, 0, consts.ErrVipRequired.Code(), nil
		}
		if quota.WechatRemaining <= 0 {
			return false, false, 0, consts.ErrDailyQuotaExceeded.Code(), nil
		}
		return true, true, quota.WechatRemaining, 0, nil
	case "video":
		if !anyVIP && quota.VideoRemaining <= 0 {
			return false, false, 0, consts.ErrVipRequired.Code(), nil
		}
		if quota.VideoRemaining <= 0 {
			return false, false, 0, consts.ErrDailyQuotaExceeded.Code(), nil
		}
		return true, true, quota.VideoRemaining, 0, nil
	case "chat":
		total := quota.FemaleChatRemaining + quota.ChatRemaining
		if total <= 0 {
			if !anyVIP {
				return false, false, 0, consts.ErrVipRequired.Code(), nil
			}
			return false, false, 0, consts.ErrDailyQuotaExceeded.Code(), nil
		}
		// Female free trial consumes silently; VIP quota asks user confirmation or reports remaining.
		return true, quota.FemaleChatRemaining == 0, total, 0, nil
	default:
		return false, false, 0, consts.ErrInvalidParam.Code(), nil
	}
}

// EnsureDailyUsageRow creates today's vip_daily_usage row safely on conflict.
func EnsureDailyUsageRow(ctx context.Context, userID int64) (string, error) {
	today := TodayShanghaiStr()
	_, err := g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO vip_daily_usage(user_id, usage_date) VALUES($1, $2::date) ON CONFLICT (user_id, usage_date) DO NOTHING`,
		userID, today)
	return today, err
}

// ConsumeActionQuota atomically checks and deducts today's quota (preferring female free trial for chat)
// and appends a vip_usage_records entry. When the hot switch is disabled, it allows without deducting.
func ConsumeActionQuota(ctx context.Context, userID, targetUserID int64, action string, resourceID *int64) (consumed bool, remaining int, err error) {
	enabled, err := FeatureEnabled(ctx, action)
	if err != nil {
		return false, 0, err
	}
	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", userID).Scan(&prof); err != nil {
		return false, 0, err
	}
	sex := ""
	if prof != nil {
		sex = prof.Sex
	}
	if !enabled {
		q, e := ComputeQuota(ctx, userID, sex)
		if e != nil {
			return false, 0, e
		}
		switch action {
		case "wechat":
			return false, q.WechatRemaining, nil
		case "chat":
			return false, q.ChatRemaining + q.FemaleChatRemaining, nil
		case "video":
			return false, q.VideoRemaining, nil
		}
		return false, 0, nil
	}

	today, err := EnsureDailyUsageRow(ctx, userID)
	if err != nil {
		return false, 0, err
	}

	txErr := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		// Serialize per user per day to avoid concurrent quota overdrafts.
		var usage entity.VipDailyUsage
		rows, e := tx.GetAll(`SELECT * FROM vip_daily_usage WHERE user_id=$1 AND usage_date=$2::date FOR UPDATE`, userID, today)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return gerror.NewCode(consts.ErrInternal)
		}
		if e = rows[0].Struct(&usage); e != nil {
			return e
		}

		q, e := ComputeQuota(txCtx, userID, sex)
		if e != nil {
			return e
		}
		vipActive, svipActive, _, e := ActiveMemberships(txCtx, userID)
		if e != nil {
			return e
		}
		anyVIP := vipActive || svipActive

		switch action {
		case "chat":
			switch {
			case q.FemaleChatRemaining > 0:
				if _, e = g.DB().Ctx(txCtx).Exec(txCtx,
					`UPDATE vip_daily_usage SET female_chat_used = female_chat_used + 1, updated_at = now() WHERE id = $1`, usage.Id); e != nil {
					return e
				}
				remaining = q.FemaleChatRemaining - 1 + q.ChatRemaining
			case q.ChatRemaining > 0:
				if _, e = g.DB().Ctx(txCtx).Exec(txCtx,
					`UPDATE vip_daily_usage SET chat_used = chat_used + 1, updated_at = now() WHERE id = $1`, usage.Id); e != nil {
					return e
				}
				remaining = q.ChatRemaining - 1
			default:
				if !anyVIP {
					return gerror.NewCode(consts.ErrVipRequired)
				}
				return gerror.NewCode(consts.ErrDailyQuotaExceeded)
			}
		case "wechat":
			if q.WechatRemaining <= 0 {
				if !anyVIP {
					return gerror.NewCode(consts.ErrVipRequired)
				}
				return gerror.NewCode(consts.ErrDailyQuotaExceeded)
			}
			if _, e = g.DB().Ctx(txCtx).Exec(txCtx,
				`UPDATE vip_daily_usage SET wechat_used = wechat_used + 1, updated_at = now() WHERE id = $1`, usage.Id); e != nil {
				return e
			}
			remaining = q.WechatRemaining - 1
		case "video":
			if q.VideoRemaining <= 0 {
				if !anyVIP {
					return gerror.NewCode(consts.ErrVipRequired)
				}
				return gerror.NewCode(consts.ErrDailyQuotaExceeded)
			}
			if _, e = g.DB().Ctx(txCtx).Exec(txCtx,
				`UPDATE vip_daily_usage SET video_used = video_used + 1, updated_at = now() WHERE id = $1`, usage.Id); e != nil {
				return e
			}
			remaining = q.VideoRemaining - 1
		default:
			return gerror.NewCode(consts.ErrInvalidParam)
		}

		var resVal any
		if resourceID != nil {
			resVal = *resourceID
		}
		_, e = g.DB().Ctx(txCtx).Exec(txCtx,
			`INSERT INTO vip_usage_records(user_id, target_user_id, action, resource_id, usage_date) VALUES($1,$2,$3,$4,$5::date)`,
			userID, targetUserID, action, resVal, today)
		return e
	})
	if txErr != nil {
		return false, 0, txErr
	}
	return true, remaining, nil
}
