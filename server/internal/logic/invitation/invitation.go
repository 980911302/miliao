package invitation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/invitation/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sInvitation struct{}

func init() { service.RegisterInvitation(&sInvitation{}) }

func storageOrNil() providers.ObjectStorage {
	s, err := providers.NewStorage()
	if err != nil {
		return nil
	}
	return s
}

func (s *sInvitation) buildItems(ctx context.Context, viewerID int64, rows []entity.Invitations) ([]shared.Invitation, error) {
	if len(rows) == 0 {
		return []shared.Invitation{}, nil
	}
	authorIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		authorIDs = append(authorIDs, r.UserId)
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, authorIDs, storageOrNil())
	if err != nil {
		return nil, err
	}
	out := make([]shared.Invitation, 0, len(rows))
	for _, r := range rows {
		starts := ""
		if r.StartsOn != nil {
			starts = r.StartsOn.Format("Y-m-d")
		}
		ends := ""
		if r.EndsOn != nil {
			ends = r.EndsOn.Format("Y-m-d")
		}
		var created int64
		if r.CreatedAt != nil {
			created = r.CreatedAt.Unix()
		}
		out = append(out, shared.Invitation{
			ID:              r.Id,
			Author:          cards[r.UserId],
			Scene:           r.Scene,
			OriginCity:      r.OriginCity,
			DestinationCity: r.DestinationCity,
			StartsOn:        starts,
			EndsOn:          ends,
			Plan:            r.Plan,
			POIName:         r.PoiName,
			Latitude:        r.Latitude,
			Longitude:       r.Longitude,
			CreatedAt:       created,
		})
	}
	return out, nil
}

func (s *sInvitation) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	viewerID := identity.From(ctx).ID
	whereParts := []string{
		"i.deleted_at IS NULL",
		"u.status = 'active'",
		"NOT EXISTS (SELECT 1 FROM blacklist b WHERE (b.user_id = $1 AND b.target_user_id = i.user_id) OR (b.user_id = i.user_id AND b.target_user_id = $1))",
	}
	args := []any{viewerID}
	argIdx := 2
	if req.Scene != "" {
		whereParts = append(whereParts, fmt.Sprintf("i.scene = $%d", argIdx))
		args = append(args, req.Scene)
		argIdx++
	}
	fromSQL := `FROM invitations i JOIN users u ON u.id = i.user_id WHERE ` + strings.Join(whereParts, " AND ")
	totalVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) `+fromSQL, args...)
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	rawRows, err := g.DB().Ctx(ctx).GetAll(ctx,
		`SELECT i.* `+fromSQL+fmt.Sprintf(` ORDER BY random() LIMIT $%d OFFSET $%d`, argIdx, argIdx+1),
		queryArgs...)
	if err != nil {
		return nil, err
	}
	rows := make([]entity.Invitations, 0, len(rawRows))
	for _, rr := range rawRows {
		var inv entity.Invitations
		if e := rr.Struct(&inv); e != nil {
			return nil, e
		}
		rows = append(rows, inv)
	}
	items, err := s.buildItems(ctx, viewerID, rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListRes{Items: items, Total: totalVal.Int()}, nil
}

func (s *sInvitation) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.Invitations.Ctx(ctx).Where("user_id", uid).WhereNull("deleted_at")
	if req.Scene != "" {
		m = m.Where("scene", req.Scene)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Invitations
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items, err := s.buildItems(ctx, uid, rows)
	if err != nil {
		return nil, err
	}
	return &v1.MineRes{Items: items, Total: total}, nil
}

func (s *sInvitation) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	uid := identity.From(ctx).ID
	startsOn, err := time.Parse("2006-01-02", req.StartsOn)
	if err != nil {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	endsOn, err := time.Parse("2006-01-02", req.EndsOn)
	if err != nil || endsOn.Before(startsOn) {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	plan, err := configcenter.FilterText(ctx, strings.TrimSpace(req.Plan))
	if err != nil {
		return nil, err
	}
	id, err := dao.Invitations.Ctx(ctx).Data(g.Map{
		"user_id":          uid,
		"scene":            req.Scene,
		"origin_city":      strings.TrimSpace(req.OriginCity),
		"destination_city": strings.TrimSpace(req.DestinationCity),
		"starts_on":        req.StartsOn,
		"ends_on":          req.EndsOn,
		"plan":             plan,
		"poi_name":         strings.TrimSpace(req.POIName),
		"latitude":         req.Latitude,
		"longitude":        req.Longitude,
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &v1.CreateRes{ID: id}, nil
}

func (s *sInvitation) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	viewerID := identity.From(ctx).ID
	var inv *entity.Invitations
	if err := dao.Invitations.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&inv); err != nil {
		return nil, err
	}
	if inv == nil {
		return nil, gerror.NewCode(consts.ErrInvitationNotFound)
	}
	var author *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", inv.UserId).Scan(&author); err != nil {
		return nil, err
	}
	if author == nil || author.Status != "active" {
		return nil, gerror.NewCode(consts.ErrInvitationNotFound)
	}
	if inv.UserId != viewerID {
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, viewerID, inv.UserId)
		if err != nil {
			return nil, err
		}
		if byPeer {
			return nil, gerror.NewCode(consts.ErrBlockedByPeer)
		}
		if byMe {
			return nil, gerror.NewCode(consts.ErrInBlacklist)
		}
	}
	items, err := s.buildItems(ctx, viewerID, []entity.Invitations{*inv})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &v1.DetailRes{Invitation: items[0]}, nil
}

func (s *sInvitation) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	uid := identity.From(ctx).ID
	var inv *entity.Invitations
	if err := dao.Invitations.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&inv); err != nil {
		return nil, err
	}
	if inv == nil {
		return nil, gerror.NewCode(consts.ErrInvitationNotFound)
	}
	if inv.UserId != uid {
		return nil, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	_, err := dao.Invitations.Ctx(ctx).Where("id", req.ID).Data(g.Map{
		"deleted_at": time.Now(),
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}
