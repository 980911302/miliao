package blacklist

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/blacklist/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sBlacklist struct{}

func init() { service.RegisterBlacklist(&sBlacklist{}) }

func (s *sBlacklist) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.Blacklist.Ctx(ctx).Where("user_id", uid)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Blacklist
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.TargetUserId)
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	var storage providers.ObjectStorage
	if st, e := providers.NewStorage(); e == nil {
		storage = st
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, ids, storage)
	if err != nil {
		return nil, err
	}
	items := make([]shared.UserCard, 0, len(ids))
	for _, id := range ids {
		if c, ok := cards[id]; ok {
			items = append(items, c)
		}
	}
	return &v1.ListRes{Items: items, Total: total}, nil
}

func (s *sBlacklist) Add(ctx context.Context, req *v1.AddReq) (*v1.AddRes, error) {
	uid := identity.From(ctx).ID
	if req.UserID == uid {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	cnt, err := dao.Users.Ctx(ctx).Where("id", req.UserID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err = g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO blacklist(user_id, target_user_id) VALUES($1,$2) ON CONFLICT (user_id, target_user_id) DO NOTHING`,
		uid, req.UserID)
	if err != nil {
		return nil, err
	}
	return &v1.AddRes{}, nil
}

func (s *sBlacklist) Remove(ctx context.Context, req *v1.RemoveReq) (*v1.RemoveRes, error) {
	uid := identity.From(ctx).ID
	_, err := dao.Blacklist.Ctx(ctx).Where("user_id", uid).Where("target_user_id", req.UserID).Delete()
	if err != nil {
		return nil, err
	}
	return &v1.RemoveRes{}, nil
}
