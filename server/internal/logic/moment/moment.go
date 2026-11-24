package moment

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/moment/v1"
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

type sMoment struct{}

func init() { service.RegisterMoment(&sMoment{}) }

func storageOrNil() providers.ObjectStorage {
	s, err := providers.NewStorage()
	if err != nil {
		return nil
	}
	return s
}

func (s *sMoment) buildMoments(ctx context.Context, viewerID int64, rows []entity.Moments) ([]shared.Moment, error) {
	if len(rows) == 0 {
		return []shared.Moment{}, nil
	}
	storage := storageOrNil()
	viewerLat, viewerLng, _, err := domain.ViewerCoords(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	authorIDs := make([]int64, 0, len(rows))
	momentIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		authorIDs = append(authorIDs, r.UserId)
		momentIDs = append(momentIDs, r.Id)
	}
	cards, err := domain.BuildUserCards(ctx, viewerLat, viewerLng, authorIDs, storage)
	if err != nil {
		return nil, err
	}

	likeCounts := map[int64]int{}
	likedByMe := map[int64]bool{}
	placeholders := make([]string, len(momentIDs))
	args := make([]any, len(momentIDs))
	for i, id := range momentIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	inClause := strings.Join(placeholders, ",")

	cntRows, err := g.DB().Ctx(ctx).GetAll(ctx, `SELECT moment_id, count(*) AS cnt FROM moment_likes WHERE moment_id IN (`+inClause+`) GROUP BY moment_id`, args...)
	if err != nil {
		return nil, err
	}
	for _, r := range cntRows {
		likeCounts[r["moment_id"].Int64()] = r["cnt"].Int()
	}

	myArgs := append([]any{viewerID}, args...)
	myPlaceholders := make([]string, len(momentIDs))
	for i := range momentIDs {
		myPlaceholders[i] = fmt.Sprintf("$%d", i+2)
	}
	myRows, err := g.DB().Ctx(ctx).GetAll(ctx, `SELECT moment_id FROM moment_likes WHERE user_id=$1 AND moment_id IN (`+strings.Join(myPlaceholders, ",")+`)`, myArgs...)
	if err != nil {
		return nil, err
	}
	for _, r := range myRows {
		likedByMe[r["moment_id"].Int64()] = true
	}

	out := make([]shared.Moment, 0, len(rows))
	for _, r := range rows {
		var rawKeys []string
		if r.MediaKeys != "" {
			_ = json.Unmarshal([]byte(r.MediaKeys), &rawKeys)
		}
		urls := make([]string, 0, len(rawKeys))
		for _, k := range rawKeys {
			urls = append(urls, domain.PresignURL(ctx, storage, k))
		}
		var created int64
		if r.CreatedAt != nil {
			created = r.CreatedAt.Unix()
		}
		out = append(out, shared.Moment{
			ID:        r.Id,
			Author:    cards[r.UserId],
			Kind:      r.Kind,
			Content:   r.Content,
			MediaURLs: urls,
			CoverURL:  domain.PresignURL(ctx, storage, r.CoverKey),
			City:      r.City,
			IPRegion:  r.IpRegion,
			LikeCount: likeCounts[r.Id],
			Liked:     likedByMe[r.Id],
			CreatedAt: created,
		})
	}
	return out, nil
}

func (s *sMoment) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	viewerID := identity.From(ctx).ID
	if req.UserID > 0 && req.UserID != viewerID {
		var vp, tp *entity.UserProfiles
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", viewerID).Scan(&vp)
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", req.UserID).Scan(&tp)
		if vp != nil && tp != nil && vp.Sex != "" && tp.Sex != "" && vp.Sex == tp.Sex {
			return nil, gerror.NewCode(consts.ErrSameSexDetailForbidden)
		}
	}

	whereParts := []string{
		"m.deleted_at IS NULL",
		"u.status = 'active'",
		"NOT EXISTS (SELECT 1 FROM blacklist b WHERE (b.user_id = $1 AND b.target_user_id = m.user_id) OR (b.user_id = m.user_id AND b.target_user_id = $1))",
	}
	args := []any{viewerID}
	argIdx := 2

	if req.UserID > 0 {
		whereParts = append(whereParts, fmt.Sprintf("m.user_id = $%d", argIdx))
		args = append(args, req.UserID)
		argIdx++
	} else if req.Scope == "nearby" {
		_, _, viewerCity, err := domain.ViewerCoords(ctx, viewerID)
		if err != nil {
			return nil, err
		}
		if viewerCity != "" {
			whereParts = append(whereParts, fmt.Sprintf("m.city = $%d", argIdx))
			args = append(args, viewerCity)
			argIdx++
		}
	}

	fromSQL := ` FROM moments m JOIN users u ON u.id = m.user_id WHERE ` + strings.Join(whereParts, " AND ")
	totalVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) `+fromSQL, args...)
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)

	queryArgs := append(append([]any{}, args...), pageSize, offset)
	rawRows, err := g.DB().Ctx(ctx).GetAll(ctx,
		`SELECT m.* `+fromSQL+fmt.Sprintf(` ORDER BY m.created_at DESC, m.id DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1),
		queryArgs...)
	if err != nil {
		return nil, err
	}
	rows := make([]entity.Moments, 0, len(rawRows))
	for _, rr := range rawRows {
		var m entity.Moments
		if e := rr.Struct(&m); e != nil {
			return nil, e
		}
		rows = append(rows, m)
	}
	items, err := s.buildMoments(ctx, viewerID, rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListRes{Items: items, Total: totalVal.Int()}, nil
}

func (s *sMoment) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.Moments.Ctx(ctx).Where("user_id", uid).WhereNull("deleted_at")
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Moments
	if err = m.OrderDesc("created_at, id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items, err := s.buildMoments(ctx, uid, rows)
	if err != nil {
		return nil, err
	}
	return &v1.MineRes{Items: items, Total: total}, nil
}

func (s *sMoment) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	uid := identity.From(ctx).ID
	needVIP, err := configcenter.Decode[bool](ctx, "app.dynamicAuthority")
	if err != nil {
		return nil, err
	}
	if needVIP {
		vipActive, svipActive, _, e := domain.ActiveMemberships(ctx, uid)
		if e != nil {
			return nil, e
		}
		if !vipActive && !svipActive {
			return nil, gerror.NewCode(consts.ErrDynamicVipRequired)
		}
	}

	content := strings.TrimSpace(req.Content)
	switch req.Kind {
	case "text":
		if content == "" || len(req.MediaKeys) > 0 {
			return nil, gerror.NewCode(consts.ErrInvalidParam)
		}
	case "image":
		if len(req.MediaKeys) < 1 || len(req.MediaKeys) > 9 {
			return nil, gerror.NewCode(consts.ErrInvalidParam)
		}
	case "video":
		if len(req.MediaKeys) != 1 {
			return nil, gerror.NewCode(consts.ErrInvalidParam)
		}
	default:
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	for _, k := range req.MediaKeys {
		if err = domain.VerifyOwnedSafeMedia(ctx, uid, k); err != nil {
			return nil, err
		}
	}
	coverKey := ""
	if req.Kind == "video" && len(req.MediaKeys) == 1 {
		candidate := req.MediaKeys[0] + ".cover.jpg"
		if st := storageOrNil(); st != nil {
			if _, _, e := st.Stat(ctx, candidate); e == nil {
				coverKey = candidate
			}
		}
	}

	filtered, err := configcenter.FilterText(ctx, content)
	if err != nil {
		return nil, err
	}
	_, _, city, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	ipRegion, err := dao.Users.Ctx(ctx).Where("id", uid).Value("ip_region")
	if err != nil {
		return nil, err
	}
	keys := req.MediaKeys
	if keys == nil {
		keys = []string{}
	}
	keysJSON, err := json.Marshal(keys)
	if err != nil {
		return nil, err
	}

	id, err := dao.Moments.Ctx(ctx).Data(g.Map{
		"user_id":    uid,
		"kind":       req.Kind,
		"content":    filtered,
		"media_keys": string(keysJSON),
		"cover_key":  coverKey,
		"city":       city,
		"ip_region":  ipRegion.String(),
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &v1.CreateRes{ID: id}, nil
}

func (s *sMoment) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	viewerID := identity.From(ctx).ID
	var m *entity.Moments
	if err := dao.Moments.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, gerror.NewCode(consts.ErrMomentNotFound)
	}
	var author *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", m.UserId).Scan(&author); err != nil {
		return nil, err
	}
	if author == nil || author.Status != "active" {
		return nil, gerror.NewCode(consts.ErrMomentNotFound)
	}
	if m.UserId != viewerID {
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, viewerID, m.UserId)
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
	items, err := s.buildMoments(ctx, viewerID, []entity.Moments{*m})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &v1.DetailRes{Moment: items[0]}, nil
}

func (s *sMoment) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	uid := identity.From(ctx).ID
	var m *entity.Moments
	if err := dao.Moments.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, gerror.NewCode(consts.ErrMomentNotFound)
	}
	if m.UserId != uid {
		return nil, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	_, err := dao.Moments.Ctx(ctx).Where("id", req.ID).Data(g.Map{
		"deleted_at": time.Now(),
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (s *sMoment) Like(ctx context.Context, req *v1.LikeReq) (*v1.LikeRes, error) {
	uid := identity.From(ctx).ID
	var m *entity.Moments
	if err := dao.Moments.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, gerror.NewCode(consts.ErrMomentNotFound)
	}
	if m.UserId != uid {
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, uid, m.UserId)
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
	_, err := g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO moment_likes(moment_id, user_id, is_read) VALUES($1,$2,false) ON CONFLICT (moment_id, user_id) DO NOTHING`,
		req.ID, uid)
	if err != nil {
		return nil, err
	}
	return &v1.LikeRes{}, nil
}

func (s *sMoment) Unlike(ctx context.Context, req *v1.UnlikeReq) (*v1.UnlikeRes, error) {
	uid := identity.From(ctx).ID
	_, err := dao.MomentLikes.Ctx(ctx).Where("moment_id", req.ID).Where("user_id", uid).Delete()
	if err != nil {
		return nil, err
	}
	return &v1.UnlikeRes{}, nil
}

func (s *sMoment) Likes(ctx context.Context, req *v1.LikesReq) (*v1.LikesRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)

	fromSQL := `FROM moment_likes ml JOIN moments m ON m.id = ml.moment_id WHERE m.user_id = $1 AND m.deleted_at IS NULL AND ml.user_id <> $1`
	totalVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) `+fromSQL, uid)
	if err != nil {
		return nil, err
	}
	rows, err := g.DB().Ctx(ctx).GetAll(ctx,
		`SELECT ml.id, ml.user_id, ml.moment_id, ml.created_at `+fromSQL+` ORDER BY ml.id DESC LIMIT $2 OFFSET $3`,
		uid, pageSize, offset)
	if err != nil {
		return nil, err
	}
	likerIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		likerIDs = append(likerIDs, r["user_id"].Int64())
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, likerIDs, storageOrNil())
	if err != nil {
		return nil, err
	}
	items := make([]v1.LikeNotification, 0, len(rows))
	for _, r := range rows {
		items = append(items, v1.LikeNotification{
			ID:        r["id"].Int64(),
			User:      cards[r["user_id"].Int64()],
			MomentID:  r["moment_id"].Int64(),
			CreatedAt: r["created_at"].GTime().Unix(),
		})
	}
	_, _ = g.DB().Ctx(ctx).Exec(ctx,
		`UPDATE moment_likes ml SET is_read = true, updated_at = now() FROM moments m WHERE ml.moment_id = m.id AND m.user_id = $1 AND ml.is_read = false`,
		uid)
	return &v1.LikesRes{Items: items, Total: totalVal.Int()}, nil
}

func (s *sMoment) News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error) {
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.TourismNews.Ctx(ctx).Where("published", true).WhereNull("deleted_at")
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.TourismNews
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	storage := storageOrNil()
	items := make([]shared.News, 0, len(rows))
	for _, r := range rows {
		var created int64
		if r.CreatedAt != nil {
			created = r.CreatedAt.Unix()
		}
		items = append(items, shared.News{
			ID:        r.Id,
			Title:     r.Title,
			CoverURL:  domain.PresignURL(ctx, storage, r.CoverKey),
			Content:   r.Content,
			Published: r.Published,
			CreatedAt: created,
		})
	}
	return &v1.NewsRes{Items: items, Total: total}, nil
}

func (s *sMoment) NewsDetail(ctx context.Context, req *v1.NewsDetailReq) (*v1.NewsDetailRes, error) {
	var r *entity.TourismNews
	if err := dao.TourismNews.Ctx(ctx).Where("id", req.ID).Where("published", true).WhereNull("deleted_at").Scan(&r); err != nil {
		return nil, err
	}
	if r == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	var created int64
	if r.CreatedAt != nil {
		created = r.CreatedAt.Unix()
	}
	return &v1.NewsDetailRes{
		News: shared.News{
			ID:        r.Id,
			Title:     r.Title,
			CoverURL:  domain.PresignURL(ctx, storageOrNil(), r.CoverKey),
			Content:   r.Content,
			Published: r.Published,
			CreatedAt: created,
		},
	}, nil
}
