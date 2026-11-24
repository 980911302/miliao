package discovery

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"server/api/discovery/v1"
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

type sDiscovery struct{}

func init() { service.RegisterDiscovery(&sDiscovery{}) }

func (s *sDiscovery) Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error) {
	viewerID := identity.From(ctx).ID
	var viewerProf *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", viewerID).Scan(&viewerProf); err != nil {
		return nil, err
	}

	// 高级筛选会员权限锁（指定城市或指定性别）
	if strings.TrimSpace(req.City) != "" || strings.TrimSpace(req.Sex) != "" {
		filterLock, err := configcenter.Decode[bool](ctx, "app.filterAuthority")
		if err != nil {
			return nil, err
		}
		if filterLock {
			vipActive, svipActive, _, err := domain.ActiveMemberships(ctx, viewerID)
			if err != nil {
				return nil, err
			}
			if !vipActive && !svipActive {
				return nil, gerror.NewCode(consts.ErrFilterVipRequired)
			}
		}
	}

	viewerLat, viewerLng, viewerCity, err := domain.ViewerCoords(ctx, viewerID)
	if err != nil {
		return nil, err
	}

	targetSex := strings.TrimSpace(req.Sex)
	if targetSex == "" && viewerProf != nil {
		switch viewerProf.Sex {
		case "male":
			targetSex = "female"
		case "female":
			targetSex = "male"
		}
	}

	whereParts := []string{
		"u.status = 'active'",
		"u.id <> $1",
		"p.onboarding_step >= 1",
		"NOT EXISTS (SELECT 1 FROM blacklist b WHERE (b.user_id = $1 AND b.target_user_id = u.id) OR (b.user_id = u.id AND b.target_user_id = $1))",
	}
	args := []any{viewerID}
	argIdx := 2

	if targetSex != "" {
		whereParts = append(whereParts, fmt.Sprintf("p.sex = $%d", argIdx))
		args = append(args, targetSex)
		argIdx++
	}

	targetCity := strings.TrimSpace(req.City)
	if targetCity == "" && req.Tab == "nearby" && viewerCity != "" {
		targetCity = viewerCity
	}
	if targetCity != "" {
		whereParts = append(whereParts, fmt.Sprintf("COALESCE(NULLIF(loc.city, ''), p.city) = $%d", argIdx))
		args = append(args, targetCity)
		argIdx++
	}

	whereSQL := strings.Join(whereParts, " AND ")
	baseFrom := `
		FROM users u
		JOIN user_profiles p ON p.user_id = u.id
		LEFT JOIN user_locations loc ON loc.user_id = u.id AND loc.is_current = true
		WHERE ` + whereSQL

	totalVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) `+baseFrom, args...)
	if err != nil {
		return nil, err
	}
	total := totalVal.Int()

	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)

	var orderBy string
	switch req.Tab {
	case "nearby":
		if viewerLat != nil && viewerLng != nil {
			latIdx := argIdx
			lngIdx := argIdx + 1
			args = append(args, *viewerLat, *viewerLng)
			argIdx += 2
			orderBy = fmt.Sprintf(`
				CASE WHEN loc.latitude IS NOT NULL AND loc.longitude IS NOT NULL THEN 0 ELSE 1 END ASC,
				((loc.latitude - $%d)*(loc.latitude - $%d) + (loc.longitude - $%d)*(loc.longitude - $%d)) ASC,
				u.last_active_at DESC,
				u.id DESC`, latIdx, latIdx, lngIdx, lngIdx)
		} else {
			orderBy = `
				CASE WHEN u.last_active_at >= now() - interval '5 minutes' THEN 0 ELSE 1 END ASC,
				p.is_real_person_verified DESC,
				u.last_active_at DESC,
				u.id DESC`
		}
	case "new":
		orderBy = `u.created_at DESC, u.id DESC`
	default: // recommended
		orderBy = `
			CASE WHEN u.last_active_at >= now() - interval '5 minutes' THEN 0 ELSE 1 END ASC,
			p.is_real_person_verified DESC,
			u.last_active_at DESC,
			u.id DESC`
	}

	limitIdx := argIdx
	offsetIdx := argIdx + 1
	args = append(args, pageSize, offset)

	rows, err := g.DB().Ctx(ctx).GetAll(ctx,
		`SELECT u.id `+baseFrom+` ORDER BY `+orderBy+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, limitIdx, offsetIdx),
		args...,
	)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r["id"].Int64())
	}

	var storage providers.ObjectStorage
	if s, e := providers.NewStorage(); e == nil {
		storage = s
	}
	cardsMap, err := domain.BuildUserCards(ctx, viewerLat, viewerLng, ids, storage)
	if err != nil {
		return nil, err
	}
	items := make([]shared.UserCard, 0, len(ids))
	for _, id := range ids {
		if card, ok := cardsMap[id]; ok {
			items = append(items, card)
		}
	}

	// 推荐榜单在页内分别对“在线群”与“离线群”做适度随机打散，保证新鲜度且在线仍优先
	if req.Tab == "recommended" && len(items) > 1 {
		split := 0
		for split < len(items) && items[split].Online {
			split++
		}
		rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(viewerID+1)))
		if split > 1 {
			online := items[:split]
			rng.Shuffle(len(online), func(i, j int) { online[i], online[j] = online[j], online[i] })
		}
		if len(items)-split > 1 {
			offline := items[split:]
			rng.Shuffle(len(offline), func(i, j int) { offline[i], offline[j] = offline[j], offline[i] })
		}
	}

	return &v1.UsersRes{
		Items: items,
		Total: total,
	}, nil
}
