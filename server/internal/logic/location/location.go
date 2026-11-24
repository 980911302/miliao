package location

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"server/api/shared"
	v1 "server/api/location/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sLocation struct{}

func init() { service.RegisterLocation(&sLocation{}) }

func (s *sLocation) Report(ctx context.Context, req *v1.ReportReq) (*v1.ReportRes, error) {
	uid := identity.From(ctx).ID
	resolver, err := providers.NewLocationResolver()
	if err != nil {
		return nil, err
	}
	city, address, err := resolver.ReverseGeocode(ctx, req.Latitude, req.Longitude)
	if err != nil || city == "" {
		return nil, gerror.NewCode(consts.ErrLocationParseFailed)
	}

	err = g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		var curr *entity.UserLocations
		rows, e := tx.GetAll(`SELECT * FROM user_locations WHERE user_id=$1 AND is_current=true FOR UPDATE`, uid)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			var loc entity.UserLocations
			if e = rows[0].Struct(&loc); e != nil {
				return e
			}
			curr = &loc
		}
		if curr != nil && curr.City == city {
			_, e = tx.Exec(`UPDATE user_locations SET latitude=$1, longitude=$2, address=$3, updated_at=now() WHERE id=$4`,
				req.Latitude, req.Longitude, address, curr.Id)
			return e
		}
		if curr != nil {
			if _, e = tx.Exec(`UPDATE user_locations SET is_current=false, updated_at=now() WHERE id=$1`, curr.Id); e != nil {
				return e
			}
		}
		_, e = dao.UserLocations.Ctx(txCtx).Data(g.Map{
			"user_id":    uid,
			"latitude":   req.Latitude,
			"longitude":  req.Longitude,
			"city":       city,
			"address":    address,
			"is_current": true,
			"created_at": time.Now(),
		}).Insert()
		return e
	})
	if err != nil {
		return nil, err
	}
	ipRegion, err := dao.Users.Ctx(ctx).Where("id", uid).Value("ip_region")
	if err != nil {
		return nil, err
	}
	return &v1.ReportRes{
		City:     city,
		Address:  address,
		IPRegion: ipRegion.String(),
	}, nil
}

func (s *sLocation) History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error) {
	viewerID := identity.From(ctx).ID
	var target *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", req.UserID).Scan(&target); err != nil {
		return nil, err
	}
	if target == nil || target.Status != "active" {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	if viewerID != req.UserID {
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, viewerID, req.UserID)
		if err != nil {
			return nil, err
		}
		if byPeer {
			return nil, gerror.NewCode(consts.ErrBlockedByPeer)
		}
		if byMe {
			return nil, gerror.NewCode(consts.ErrInBlacklist)
		}
		var viewerProf, targetProf *entity.UserProfiles
		if err = dao.UserProfiles.Ctx(ctx).Where("user_id", viewerID).Scan(&viewerProf); err != nil {
			return nil, err
		}
		if err = dao.UserProfiles.Ctx(ctx).Where("user_id", req.UserID).Scan(&targetProf); err != nil {
			return nil, err
		}
		if viewerProf != nil && targetProf != nil && viewerProf.Sex != "" && targetProf.Sex != "" && viewerProf.Sex == targetProf.Sex {
			return nil, gerror.NewCode(consts.ErrSameSexDetailForbidden)
		}
		_, svipActive, _, err := domain.ActiveMemberships(ctx, req.UserID)
		if err != nil {
			return nil, err
		}
		if svipActive && targetProf != nil && targetProf.HideLocations {
			return &v1.HistoryRes{Items: []shared.Location{}, Total: 0, Hidden: true}, nil
		}
	}

	var rows []entity.UserLocations
	if err := dao.UserLocations.Ctx(ctx).Where("user_id", req.UserID).OrderDesc("created_at, id").Scan(&rows); err != nil {
		return nil, err
	}
	seenCity := make(map[string]bool, len(rows))
	items := make([]shared.Location, 0, len(rows))
	for _, r := range rows {
		if r.City == "" || seenCity[r.City] {
			continue
		}
		seenCity[r.City] = true
		var ts int64
		if r.CreatedAt != nil {
			ts = r.CreatedAt.Unix()
		}
		items = append(items, shared.Location{
			City:      r.City,
			Address:   r.Address,
			VisitedAt: ts,
		})
	}
	return &v1.HistoryRes{
		Items:  items,
		Total:  len(items),
		Hidden: false,
	}, nil
}

func (s *sLocation) POISearch(ctx context.Context, req *v1.POISearchReq) (*v1.POISearchRes, error) {
	resolver, err := providers.NewLocationResolver()
	if err != nil {
		return nil, err
	}
	page, pageSize, _ := domain.NormalizePage(req.Page.Page, req.PageSize)
	items, total, err := resolver.SearchPOI(ctx, req.Keyword, req.City, req.Latitude, req.Longitude, page, pageSize)
	if err != nil {
		return nil, err
	}
	out := make([]v1.POI, 0, len(items))
	for _, item := range items {
		out = append(out, v1.POI{
			Name:      item.Name,
			Address:   item.Address,
			City:      item.City,
			Latitude:  item.Latitude,
			Longitude: item.Longitude,
		})
	}
	return &v1.POISearchRes{Items: out, Total: total}, nil
}

func (s *sLocation) Cities(_ context.Context, _ *v1.CitiesReq) (*v1.CitiesRes, error) {
	cities := providers.ChinaCities()
	out := make([]v1.City, 0, len(cities))
	for _, c := range cities {
		out = append(out, v1.City{Code: c.Code, Name: c.Name, Initial: c.Initial})
	}
	return &v1.CitiesRes{Items: out}, nil
}
