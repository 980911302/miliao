package domain

import (
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"server/api/shared"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/providers"
)

// BuildUserCards batch-constructs UserCard views for a slice of user IDs with zero N+1 queries.
func BuildUserCards(ctx context.Context, viewerLat, viewerLng *float64, userIDs []int64, storage providers.ObjectStorage) (map[int64]shared.UserCard, error) {
	out := make(map[int64]shared.UserCard, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	unique := make([]int64, 0, len(userIDs))
	seen := make(map[int64]bool, len(userIDs))
	for _, id := range userIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return out, nil
	}

	var users []entity.Users
	if err := dao.Users.Ctx(ctx).WhereIn("id", unique).Scan(&users); err != nil {
		return nil, err
	}
	userMap := make(map[int64]entity.Users, len(users))
	for _, u := range users {
		userMap[u.Id] = u
	}

	var profiles []entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).WhereIn("user_id", unique).Scan(&profiles); err != nil {
		return nil, err
	}
	profMap := make(map[int64]entity.UserProfiles, len(profiles))
	for _, p := range profiles {
		profMap[p.UserId] = p
	}

	var locs []entity.UserLocations
	if err := dao.UserLocations.Ctx(ctx).WhereIn("user_id", unique).Where("is_current", true).Scan(&locs); err != nil {
		return nil, err
	}
	locMap := make(map[int64]entity.UserLocations, len(locs))
	for _, l := range locs {
		locMap[l.UserId] = l
	}

	var memberships []entity.UserMemberships
	if err := dao.UserMemberships.Ctx(ctx).WhereIn("user_id", unique).Scan(&memberships); err != nil {
		return nil, err
	}
	now := time.Now()
	vipMap := make(map[int64]bool, len(unique))
	svipMap := make(map[int64]bool, len(unique))
	for _, m := range memberships {
		if IsMembershipActive(m, now) {
			if m.Tier == "vip" {
				vipMap[m.UserId] = true
			}
			if m.Tier == "svip" {
				svipMap[m.UserId] = true
			}
		}
	}

	for _, id := range unique {
		u, ok := userMap[id]
		if !ok {
			continue
		}
		p := profMap[id]
		city := p.City
		var distPtr *float64
		svip := svipMap[id]
		if loc, hasLoc := locMap[id]; hasLoc {
			if loc.City != "" {
				city = loc.City
			}
			// Hide distance only when target currently holds active SVIP and has enabled hide_distance.
			if viewerLat != nil && viewerLng != nil && (!svip || !p.HideDistance) {
				d := providers.HaversineKM(*viewerLat, *viewerLng, loc.Latitude, loc.Longitude)
				distPtr = &d
			}
		}

		online := false
		if v, err := g.Redis().Do(ctx, "GET", "miliao:online:"+strconv.FormatInt(id, 10)); err == nil && !v.IsNil() {
			online = true
		} else if u.LastActiveAt != nil && now.Sub(u.LastActiveAt.Time) <= 5*time.Minute {
			online = true
		}

		var bday *time.Time
		if p.Birthday != nil {
			bday = &p.Birthday.Time
		}
		var lastActive int64
		if u.LastActiveAt != nil {
			lastActive = u.LastActiveAt.Unix()
		} else if u.LastLoginAt != nil {
			lastActive = u.LastLoginAt.Unix()
		}

		out[id] = shared.UserCard{
			UserID:             id,
			Avatar:             PresignURL(ctx, storage, p.Avatar),
			Nickname:           p.Nickname,
			Sex:                p.Sex,
			Age:                ComputeAge(bday),
			HeightCM:           p.HeightCm,
			City:               city,
			IPRegion:           u.IpRegion,
			Online:             online,
			LastActiveAt:       lastActive,
			DistanceKM:         distPtr,
			RealPersonVerified: p.IsRealPersonVerified,
			AlbumVerified:      p.IsAlbumVerified,
			VideoVerified:      p.IsVideoVerified,
			VIP:                vipMap[id],
			SVIP:               svip,
		}
	}
	return out, nil
}

// ViewerCoords fetches the current active coordinates for viewerID, returning nil if GPS wasn't reported.
func ViewerCoords(ctx context.Context, viewerID int64) (lat, lng *float64, fallbackCity string, err error) {
	var loc *entity.UserLocations
	if err = dao.UserLocations.Ctx(ctx).Where("user_id", viewerID).Where("is_current", true).Scan(&loc); err != nil {
		return nil, nil, "", err
	}
	if loc != nil {
		la, lo := loc.Latitude, loc.Longitude
		return &la, &lo, loc.City, nil
	}
	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", viewerID).Scan(&prof); err != nil {
		return nil, nil, "", err
	}
	if prof != nil {
		return nil, nil, prof.City, nil
	}
	return nil, nil, "", nil
}
