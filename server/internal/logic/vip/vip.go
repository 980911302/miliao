package vip

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"server/api/shared"
	v1 "server/api/vip/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/service"
)

type sVip struct{}

func init() { service.RegisterVip(&sVip{}) }

func (s *sVip) Products(ctx context.Context, _ *v1.ProductsReq) (*v1.ProductsRes, error) {
	var prodRows []entity.VipProducts
	if err := dao.VipProducts.Ctx(ctx).Where("enabled", true).OrderAsc("tier, price_fen, id").Scan(&prodRows); err != nil {
		return nil, err
	}
	products := make([]shared.Product, 0, len(prodRows))
	for _, r := range prodRows {
		products = append(products, shared.Product{
			ID:              r.Id,
			Tier:            r.Tier,
			Name:            r.Name,
			PriceFen:        r.PriceFen,
			Months:          r.Months,
			IsPermanent:     r.IsPermanent,
			HuaweiProductID: r.HuaweiProductId,
			Enabled:         r.Enabled,
			PayQuantity:     r.PayQuantity,
		})
	}

	var tierRows []entity.VipTierConfigs
	if err := dao.VipTierConfigs.Ctx(ctx).OrderAsc("tier").Scan(&tierRows); err != nil {
		return nil, err
	}
	tiers := make([]shared.TierConfig, 0, len(tierRows))
	for _, r := range tierRows {
		tiers = append(tiers, shared.TierConfig{
			Tier:        r.Tier,
			WechatQuota: r.WechatQuota,
			ChatQuota:   r.ChatQuota,
			VideoQuota:  r.VideoQuota,
		})
	}

	return &v1.ProductsRes{Products: products, Tiers: tiers}, nil
}

func (s *sVip) Status(ctx context.Context, _ *v1.StatusReq) (*v1.StatusRes, error) {
	uid := identity.From(ctx).ID
	_, _, memberships, err := domain.ActiveMemberships(ctx, uid)
	if err != nil {
		return nil, err
	}
	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	sex := ""
	if prof != nil {
		sex = prof.Sex
	}
	quota, err := domain.ComputeQuota(ctx, uid, sex)
	if err != nil {
		return nil, err
	}
	return &v1.StatusRes{
		Memberships: memberships,
		Quota:       quota,
	}, nil
}

func (s *sVip) Authorize(ctx context.Context, req *v1.AuthorizeReq) (*v1.AuthorizeRes, error) {
	uid := identity.From(ctx).ID
	if req.TargetUserID > 0 && req.TargetUserID != uid {
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, uid, req.TargetUserID)
		if err != nil {
			return nil, err
		}
		if byPeer {
			return nil, gerror.NewCode(consts.ErrBlockedByPeer)
		}
		if byMe {
			return nil, gerror.NewCode(consts.ErrInBlacklist)
		}
		// 已经解锁过的微信号重复查看无需弹扣次确认也不再扣次
		if req.Action == "wechat" {
			cnt, e := dao.WechatUnlocks.Ctx(ctx).Where("user_id", uid).Where("target_user_id", req.TargetUserID).Count()
			if e != nil {
				return nil, e
			}
			if cnt > 0 {
				var prof *entity.UserProfiles
				_ = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof)
				sex := ""
				if prof != nil {
					sex = prof.Sex
				}
				q, e := domain.ComputeQuota(ctx, uid, sex)
				if e != nil {
					return nil, e
				}
				return &v1.AuthorizeRes{Allowed: true, ConfirmationRequired: false, Remaining: q.WechatRemaining, Code: 0}, nil
			}
		}
	}

	allowed, confirmReq, remaining, code, err := domain.CheckPrivilege(ctx, uid, req.Action)
	if err != nil {
		return nil, err
	}
	return &v1.AuthorizeRes{
		Allowed:              allowed,
		ConfirmationRequired: confirmReq,
		Remaining:            remaining,
		Code:                 code,
	}, nil
}
