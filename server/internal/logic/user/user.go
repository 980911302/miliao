package user

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"server/api/shared"
	v1 "server/api/user/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sUser struct{}

func init() { service.RegisterUser(&sUser{}) }

// ResetFemaleDailyFreeQuota resets today's female free chat counters for active female users.
func ResetFemaleDailyFreeQuota(ctx context.Context) error {
	today := domain.TodayShanghaiStr()
	_, err := g.DB().Ctx(ctx).Exec(ctx, `
		INSERT INTO vip_daily_usage(user_id, usage_date, female_chat_used)
		SELECT u.id, $1::date, 0
		FROM users u
		JOIN user_profiles p ON p.user_id = u.id
		WHERE u.status = 'active' AND p.sex = 'female'
		ON CONFLICT (user_id, usage_date) DO UPDATE SET female_chat_used = 0, updated_at = now()
	`, today)
	return err
}

// RegisterDailyQuotaCron registers the Asia/Shanghai daily female free-chat reset job.
func RegisterDailyQuotaCron(ctx context.Context) {
	var lastRunDate string
	_, _ = gcron.AddSingleton(ctx, "0 * * * * *", func(ctx context.Context) {
		now := time.Now().In(domain.ShanghaiLoc)
		today := now.Format("2006-01-02")
		if now.Hour() == 0 && now.Minute() == 0 && lastRunDate != today {
			if err := ResetFemaleDailyFreeQuota(ctx); err == nil {
				lastRunDate = today
			}
		}
	}, "miliao-female-daily-quota-reset")
}

func storageOrNil() providers.ObjectStorage {
	s, err := providers.NewStorage()
	if err != nil {
		return nil
	}
	return s
}

func (s *sUser) OnboardBasic(ctx context.Context, req *v1.OnboardBasicReq) (*v1.OnboardBasicRes, error) {
	uid := identity.From(ctx).ID
	nick := strings.TrimSpace(req.Nickname)
	if n := utf8.RuneCountInString(nick); n < 1 || n > 6 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	bday, err := time.Parse("2006-01-02", req.Birthday)
	if err != nil || bday.After(time.Now()) {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	if err = domain.VerifyOwnedSafeMedia(ctx, uid, req.AvatarKey); err != nil {
		return nil, err
	}
	err = g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		rows, e := tx.GetAll(`SELECT onboarding_step, sex FROM user_profiles WHERE user_id=$1 FOR UPDATE`, uid)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return gerror.NewCode(consts.ErrNotFound)
		}
		prevStep := rows[0]["onboarding_step"].Int()
		prevSex := rows[0]["sex"].String()
		if prevStep >= 1 && prevSex != "" && prevSex != req.Sex {
			return gerror.NewCode(consts.ErrForbidden)
		}
		step := 1
		if prevStep > 1 {
			step = prevStep
		}
		_, e = dao.UserProfiles.Ctx(txCtx).Where("user_id", uid).Data(g.Map{
			"avatar":          req.AvatarKey,
			"nickname":        nick,
			"birthday":        req.Birthday,
			"province":        strings.TrimSpace(req.Province),
			"city":            strings.TrimSpace(req.City),
			"sex":             req.Sex,
			"onboarding_step": step,
			"updated_at":      time.Now(),
		}).Update()
		return e
	})
	if err != nil {
		return nil, err
	}
	return &v1.OnboardBasicRes{}, nil
}

func (s *sUser) OnboardCharm(ctx context.Context, req *v1.OnboardCharmReq) (*v1.OnboardCharmRes, error) {
	uid := identity.From(ctx).ID
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil || prof.OnboardingStep < 1 {
		return nil, gerror.NewCode(consts.ErrProfileIncomplete)
	}
	if len(req.PortraitTags) > 10 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	sig, err := configcenter.FilterText(ctx, strings.TrimSpace(req.Signature))
	if err != nil {
		return nil, err
	}
	tags := req.PortraitTags
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, err
	}
	_, err = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Data(g.Map{
		"portrait_tags":   string(tagsJSON),
		"signature":       sig,
		"onboarding_step": 2,
		"updated_at":      time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	if prof.Sex == "female" {
		_, _ = domain.EnsureDailyUsageRow(ctx, uid)
	}
	return &v1.OnboardCharmRes{}, nil
}

func (s *sUser) buildFullProfile(ctx context.Context, viewerID, targetID int64, viewerLat, viewerLng *float64) (shared.Profile, error) {
	storage := storageOrNil()
	cards, err := domain.BuildUserCards(ctx, viewerLat, viewerLng, []int64{targetID}, storage)
	if err != nil {
		return shared.Profile{}, err
	}
	card, ok := cards[targetID]
	if !ok {
		return shared.Profile{}, gerror.NewCode(consts.ErrNotFound)
	}
	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", targetID).Scan(&prof); err != nil {
		return shared.Profile{}, err
	}
	if prof == nil {
		return shared.Profile{}, gerror.NewCode(consts.ErrNotFound)
	}
	var tags []string
	if prof.PortraitTags != "" {
		_ = json.Unmarshal([]byte(prof.PortraitTags), &tags)
	}
	if tags == nil {
		tags = []string{}
	}
	bdayStr := ""
	if prof.Birthday != nil && !prof.Birthday.IsZero() {
		bdayStr = prof.Birthday.Format("Y-m-d")
	}

	var photoRows []entity.UserPhotos
	if err = dao.UserPhotos.Ctx(ctx).Where("user_id", targetID).WhereNull("deleted_at").OrderDesc("id").Scan(&photoRows); err != nil {
		return shared.Profile{}, err
	}
	photos := make([]shared.Photo, 0, len(photoRows))
	for _, r := range photoRows {
		photos = append(photos, shared.Photo{
			ID:          r.Id,
			URL:         domain.PresignURL(ctx, storage, r.ObjectKey),
			FaceMatched: r.IsFaceMatched,
		})
	}

	locations := make([]shared.Location, 0)
	showLocations := viewerID == targetID || !card.SVIP || !prof.HideLocations
	if showLocations {
		var locRows []entity.UserLocations
		if err = dao.UserLocations.Ctx(ctx).Where("user_id", targetID).OrderDesc("created_at, id").Scan(&locRows); err != nil {
			return shared.Profile{}, err
		}
		seenCity := make(map[string]bool, len(locRows))
		for _, lr := range locRows {
			if lr.City == "" || seenCity[lr.City] {
				continue
			}
			seenCity[lr.City] = true
			var ts int64
			if lr.CreatedAt != nil {
				ts = lr.CreatedAt.Unix()
			}
			locations = append(locations, shared.Location{
				City:      lr.City,
				Address:   lr.Address,
				VisitedAt: ts,
			})
		}
	}

	followCnt, err := dao.Follows.Ctx(ctx).Where("user_id", targetID).Count()
	if err != nil {
		return shared.Profile{}, err
	}
	fanCnt, err := dao.Follows.Ctx(ctx).Where("target_user_id", targetID).Count()
	if err != nil {
		return shared.Profile{}, err
	}
	likeVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) FROM moment_likes ml JOIN moments m ON m.id=ml.moment_id WHERE m.user_id=$1 AND m.deleted_at IS NULL`, targetID)
	if err != nil {
		return shared.Profile{}, err
	}
	following := false
	mutual := false
	if viewerID > 0 && viewerID != targetID {
		n1, _ := dao.Follows.Ctx(ctx).Where("user_id", viewerID).Where("target_user_id", targetID).Count()
		n2, _ := dao.Follows.Ctx(ctx).Where("user_id", targetID).Where("target_user_id", viewerID).Count()
		following = n1 > 0
		mutual = n1 > 0 && n2 > 0
	}

	return shared.Profile{
		UserCard:       card,
		Birthday:       bdayStr,
		Province:       prof.Province,
		Occupation:     prof.Occupation,
		Relationship:   prof.Relationship,
		Signature:      prof.Signature,
		PortraitTags:   tags,
		WechatMasked:   domain.MaskWechat(prof.Wechat),
		Following:      following,
		Mutual:         mutual,
		FollowCount:    followCnt,
		FanCount:       fanCnt,
		LikeCount:      likeVal.Int(),
		Photos:         photos,
		Locations:      locations,
		OnboardingStep: prof.OnboardingStep,
	}, nil
}

func (s *sUser) Me(ctx context.Context, _ *v1.MeReq) (*v1.MeRes, error) {
	uid := identity.From(ctx).ID
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	prof, err := s.buildFullProfile(ctx, uid, uid, lat, lng)
	if err != nil {
		return nil, err
	}
	return &v1.MeRes{Profile: prof}, nil
}

func (s *sUser) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.UpdateProfileRes, error) {
	uid := identity.From(ctx).ID
	nick := strings.TrimSpace(req.Nickname)
	if n := utf8.RuneCountInString(nick); n < 1 || n > 6 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	bday, err := time.Parse("2006-01-02", req.Birthday)
	if err != nil || bday.After(time.Now()) {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	if len(req.PortraitTags) > 10 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	sig, err := configcenter.FilterText(ctx, strings.TrimSpace(req.Signature))
	if err != nil {
		return nil, err
	}
	tags := req.PortraitTags
	if tags == nil {
		tags = []string{}
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, err
	}

	err = g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		var prof entity.UserProfiles
		rows, e := tx.GetAll(`SELECT * FROM user_profiles WHERE user_id=$1 FOR UPDATE`, uid)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return gerror.NewCode(consts.ErrNotFound)
		}
		if e = rows[0].Struct(&prof); e != nil {
			return e
		}

		updateData := g.Map{
			"avatar":        req.AvatarKey,
			"nickname":      nick,
			"birthday":      req.Birthday,
			"province":      strings.TrimSpace(req.Province),
			"city":          strings.TrimSpace(req.City),
			"occupation":    strings.TrimSpace(req.Occupation),
			"signature":     sig,
			"portrait_tags": string(tagsJSON),
			"updated_at":    time.Now(),
		}
		if req.HeightCM >= 100 && req.HeightCM <= 250 {
			updateData["height_cm"] = req.HeightCM
		}
		if req.Relationship == "single" || req.Relationship == "secret" {
			updateData["relationship"] = req.Relationship
		}

		// 防换照作弊联动：更换头像与原头像不一致时，自动撤销真人认证与相册认证并清空相册本人匹配标记
		if req.AvatarKey != prof.Avatar {
			if e = domain.VerifyOwnedSafeMedia(txCtx, uid, req.AvatarKey); e != nil {
				return e
			}
			if prof.IsRealPersonVerified || prof.IsAlbumVerified {
				updateData["is_real_person_verified"] = false
				updateData["is_album_verified"] = false
				if _, e = tx.Exec(`UPDATE user_photos SET is_face_matched=false, face_score=NULL, updated_at=now() WHERE user_id=$1 AND deleted_at IS NULL`, uid); e != nil {
					return e
				}
				if _, e = dao.UserVerifications.Ctx(txCtx).Data(g.Map{
					"user_id": uid,
					"kind":    "real_person",
					"status":  "revoked",
					"reason":  "修改头像自动撤销认证",
				}).Insert(); e != nil {
					return e
				}
			}
		}

		_, e = dao.UserProfiles.Ctx(txCtx).Where("user_id", uid).Data(updateData).Update()
		return e
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateProfileRes{}, nil
}

func (s *sUser) Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error) {
	viewerID := identity.From(ctx).ID
	targetID := req.UserID

	var targetUser *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", targetID).Scan(&targetUser); err != nil {
		return nil, err
	}
	if targetUser == nil || targetUser.Status != "active" {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}

	if targetID != viewerID {
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, viewerID, targetID)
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
		if err = dao.UserProfiles.Ctx(ctx).Where("user_id", targetID).Scan(&targetProf); err != nil {
			return nil, err
		}
		// 严格同性详情隔离
		if viewerProf != nil && targetProf != nil && viewerProf.Sex != "" && targetProf.Sex != "" && viewerProf.Sex == targetProf.Sex {
			return nil, gerror.NewCode(consts.ErrSameSexDetailForbidden)
		}
		// 来访记录：非 SVIP 隐身访问时记录来访次数
		_, viewerSVIP, _, err := domain.ActiveMemberships(ctx, viewerID)
		if err != nil {
			return nil, err
		}
		invisible := viewerSVIP && viewerProf != nil && viewerProf.InvisibleVisit
		if !invisible {
			_, _ = g.DB().Ctx(ctx).Exec(ctx, `
				INSERT INTO profile_visits(user_id, visitor_user_id, visit_count, last_visited_at)
				VALUES($1, $2, 1, now())
				ON CONFLICT (user_id, visitor_user_id)
				DO UPDATE SET visit_count = profile_visits.visit_count + 1, last_visited_at = now(), updated_at = now()
			`, targetID, viewerID)
		}
	}

	lat, lng, _, err := domain.ViewerCoords(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	prof, err := s.buildFullProfile(ctx, viewerID, targetID, lat, lng)
	if err != nil {
		return nil, err
	}
	return &v1.DetailRes{Profile: prof}, nil
}

func (s *sUser) BindWechat(ctx context.Context, req *v1.BindWechatReq) (*v1.BindWechatRes, error) {
	uid := identity.From(ctx).ID
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	// 女性绑定微信号必须先完成真人认证（精准检查 sex == female，避免旧版 age 字段误判坑）
	if prof.Sex == "female" {
		needVerify, err := configcenter.Decode[bool](ctx, "app.femaleWechatVerify")
		if err != nil {
			return nil, err
		}
		if needVerify && !prof.IsRealPersonVerified {
			return nil, gerror.NewCode(consts.ErrRealPersonRequiredForWechat)
		}
	}
	_, err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Data(g.Map{
		"wechat":     strings.TrimSpace(req.Wechat),
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &v1.BindWechatRes{}, nil
}

func (s *sUser) UnbindWechat(ctx context.Context, _ *v1.UnbindWechatReq) (*v1.UnbindWechatRes, error) {
	uid := identity.From(ctx).ID
	_, err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Data(g.Map{
		"wechat":     "",
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &v1.UnbindWechatRes{}, nil
}

func (s *sUser) UnlockWechat(ctx context.Context, req *v1.UnlockWechatReq) (*v1.UnlockWechatRes, error) {
	uid := identity.From(ctx).ID
	targetID := req.UserID
	if targetID == uid {
		var prof *entity.UserProfiles
		if err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
			return nil, err
		}
		if prof == nil || prof.Wechat == "" {
			return nil, gerror.NewCode(consts.ErrNotFound)
		}
		q, _ := domain.ComputeQuota(ctx, uid, prof.Sex)
		return &v1.UnlockWechatRes{Wechat: prof.Wechat, Consumed: false, Remaining: q.WechatRemaining, AfterSaleTip: "添加微信时请备注来源，加不上微信请直接举报，联系客服退还次数"}, nil
	}

	var targetUser *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", targetID).Scan(&targetUser); err != nil {
		return nil, err
	}
	if targetUser == nil || targetUser.Status != "active" {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, uid, targetID)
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
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&viewerProf); err != nil {
		return nil, err
	}
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", targetID).Scan(&targetProf); err != nil {
		return nil, err
	}
	if viewerProf != nil && targetProf != nil && viewerProf.Sex != "" && targetProf.Sex != "" && viewerProf.Sex == targetProf.Sex {
		return nil, gerror.NewCode(consts.ErrSameSexDetailForbidden)
	}
	if targetProf == nil || targetProf.Wechat == "" {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}

	const afterSaleTip = "添加微信时请备注来源，加不上微信请直接举报，联系客服退还次数"
	// 重复查看已解锁过的微信号永久不重复扣次
	cnt, err := dao.WechatUnlocks.Ctx(ctx).Where("user_id", uid).Where("target_user_id", targetID).Count()
	if err != nil {
		return nil, err
	}
	if cnt > 0 {
		sex := ""
		if viewerProf != nil {
			sex = viewerProf.Sex
		}
		q, e := domain.ComputeQuota(ctx, uid, sex)
		if e != nil {
			return nil, e
		}
		return &v1.UnlockWechatRes{
			Wechat:       targetProf.Wechat,
			Consumed:     false,
			Remaining:    q.WechatRemaining,
			AfterSaleTip: afterSaleTip,
		}, nil
	}

	consumed, remaining, err := domain.ConsumeActionQuota(ctx, uid, targetID, "wechat", nil)
	if err != nil {
		return nil, err
	}
	if _, err = g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO wechat_unlocks(user_id, target_user_id) VALUES($1,$2) ON CONFLICT (user_id, target_user_id) DO NOTHING`,
		uid, targetID); err != nil {
		return nil, err
	}
	return &v1.UnlockWechatRes{
		Wechat:       targetProf.Wechat,
		Consumed:     consumed,
		Remaining:    remaining,
		AfterSaleTip: afterSaleTip,
	}, nil
}

func (s *sUser) Photos(ctx context.Context, _ *v1.PhotosReq) (*v1.PhotosRes, error) {
	uid := identity.From(ctx).ID
	storage := storageOrNil()
	var rows []entity.UserPhotos
	if err := dao.UserPhotos.Ctx(ctx).Where("user_id", uid).WhereNull("deleted_at").OrderDesc("id").Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Photo, 0, len(rows))
	for _, r := range rows {
		items = append(items, shared.Photo{
			ID:          r.Id,
			URL:         domain.PresignURL(ctx, storage, r.ObjectKey),
			FaceMatched: r.IsFaceMatched,
		})
	}
	return &v1.PhotosRes{Items: items, Total: len(items)}, nil
}

func (s *sUser) AddPhotos(ctx context.Context, req *v1.AddPhotosReq) (*v1.AddPhotosRes, error) {
	uid := identity.From(ctx).ID
	existingCnt, err := dao.UserPhotos.Ctx(ctx).Where("user_id", uid).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	if existingCnt+len(req.ObjectKeys) > 20 {
		return nil, gerror.NewCode(consts.ErrAlbumLimitExceeded)
	}
	for _, k := range req.ObjectKeys {
		if err = domain.VerifyOwnedSafeMedia(ctx, uid, k); err != nil {
			return nil, err
		}
	}

	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}

	storage := storageOrNil()
	var avatarBytes []byte
	var faceVerifier providers.FaceVerifier
	if prof.IsRealPersonVerified && prof.Avatar != "" && storage != nil {
		if fv, e := providers.NewFaceVerifier(); e == nil {
			if rc, e2 := storage.Open(ctx, prof.Avatar); e2 == nil {
				avatarBytes, _ = io.ReadAll(io.LimitReader(rc, 20*1024*1024))
				_ = rc.Close()
				faceVerifier = fv
			}
		}
	}

	type preparedPhoto struct {
		key     string
		matched bool
		score   *float64
	}
	prepared := make([]preparedPhoto, 0, len(req.ObjectKeys))
	for _, k := range req.ObjectKeys {
		item := preparedPhoto{key: k}
		if faceVerifier != nil && len(avatarBytes) > 0 && storage != nil {
			if rc, e := storage.Open(ctx, k); e == nil {
				pBytes, _ := io.ReadAll(io.LimitReader(rc, 20*1024*1024))
				_ = rc.Close()
				if score, e2 := faceVerifier.CompareFaces(ctx, avatarBytes, pBytes); e2 == nil {
					item.score = &score
					if score > 70 {
						item.matched = true
					}
				}
			}
		}
		prepared = append(prepared, item)
	}

	err = g.DB().Transaction(ctx, func(txCtx context.Context, _ gdb.TX) error {
		for _, item := range prepared {
			row := g.Map{
				"user_id":         uid,
				"object_key":      item.key,
				"is_face_matched": item.matched,
			}
			if item.score != nil {
				row["face_score"] = *item.score
			}
			if _, e := dao.UserPhotos.Ctx(txCtx).Data(row).Insert(); e != nil {
				return e
			}
		}
		matchedCnt, e := dao.UserPhotos.Ctx(txCtx).Where("user_id", uid).Where("is_face_matched", true).WhereNull("deleted_at").Count()
		if e != nil {
			return e
		}
		albumVerified := prof.IsRealPersonVerified && matchedCnt >= 5
		if albumVerified != prof.IsAlbumVerified {
			if _, e = dao.UserProfiles.Ctx(txCtx).Where("user_id", uid).Data(g.Map{
				"is_album_verified": albumVerified,
				"updated_at":        time.Now(),
			}).Update(); e != nil {
				return e
			}
			status := "revoked"
			if albumVerified {
				status = "approved"
			}
			if _, e = dao.UserVerifications.Ctx(txCtx).Data(g.Map{
				"user_id": uid,
				"kind":    "album",
				"status":  status,
			}).Insert(); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	listRes, err := s.Photos(ctx, &v1.PhotosReq{})
	if err != nil {
		return nil, err
	}
	return &v1.AddPhotosRes{Items: listRes.Items, Total: listRes.Total}, nil
}

func (s *sUser) DeletePhoto(ctx context.Context, req *v1.DeletePhotoReq) (*v1.DeletePhotoRes, error) {
	uid := identity.From(ctx).ID
	err := g.DB().Transaction(ctx, func(txCtx context.Context, _ gdb.TX) error {
		var photo *entity.UserPhotos
		if e := dao.UserPhotos.Ctx(txCtx).Where("id", req.ID).WhereNull("deleted_at").Scan(&photo); e != nil {
			return e
		}
		if photo == nil {
			return gerror.NewCode(consts.ErrNotFound)
		}
		if photo.UserId != uid {
			return gerror.NewCode(consts.ErrNotResourceOwner)
		}
		if _, e := dao.UserPhotos.Ctx(txCtx).Where("id", req.ID).Data(g.Map{"deleted_at": time.Now(), "updated_at": time.Now()}).Update(); e != nil {
			return e
		}
		matchedCnt, e := dao.UserPhotos.Ctx(txCtx).Where("user_id", uid).Where("is_face_matched", true).WhereNull("deleted_at").Count()
		if e != nil {
			return e
		}
		if matchedCnt < 5 {
			_, e = dao.UserProfiles.Ctx(txCtx).Where("user_id", uid).Where("is_album_verified", true).Data(g.Map{
				"is_album_verified": false,
				"updated_at":        time.Now(),
			}).Update()
			return e
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeletePhotoRes{}, nil
}

func (s *sUser) Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error) {
	viewerID := identity.From(ctx).ID
	targetID := req.UserID
	if targetID != viewerID {
		var targetUser *entity.Users
		if err := dao.Users.Ctx(ctx).Where("id", targetID).Scan(&targetUser); err != nil {
			return nil, err
		}
		if targetUser == nil || targetUser.Status != "active" {
			return nil, gerror.NewCode(consts.ErrNotFound)
		}
		byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, viewerID, targetID)
		if err != nil {
			return nil, err
		}
		if byPeer {
			return nil, gerror.NewCode(consts.ErrBlockedByPeer)
		}
		if byMe {
			return nil, gerror.NewCode(consts.ErrInBlacklist)
		}
		var vp, tp *entity.UserProfiles
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", viewerID).Scan(&vp)
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", targetID).Scan(&tp)
		if vp != nil && tp != nil && vp.Sex != "" && tp.Sex != "" && vp.Sex == tp.Sex {
			return nil, gerror.NewCode(consts.ErrSameSexDetailForbidden)
		}
	}

	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.UserVideos.Ctx(ctx).Where("user_id", targetID).WhereNull("deleted_at")
	if targetID != viewerID {
		m = m.Where("status", "approved")
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.UserVideos
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	storage := storageOrNil()
	items := make([]shared.Video, 0, len(rows))
	for _, r := range rows {
		var created int64
		if r.CreatedAt != nil {
			created = r.CreatedAt.Unix()
		}
		reason := r.ReviewReason
		if targetID != viewerID {
			reason = ""
		}
		items = append(items, shared.Video{
			ID:        r.Id,
			UserID:    r.UserId,
			CoverURL:  domain.PresignURL(ctx, storage, r.CoverKey),
			Status:    r.Status,
			Reason:    reason,
			CreatedAt: created,
		})
	}
	return &v1.VideosRes{Items: items, Total: total}, nil
}

func (s *sUser) AddVideo(ctx context.Context, req *v1.AddVideoReq) (*v1.AddVideoRes, error) {
	uid := identity.From(ctx).ID
	maxMB, err := configcenter.Decode[int64](ctx, "app.videoFileSize")
	if err != nil {
		return nil, err
	}
	if req.SizeBytes > maxMB*1024*1024 {
		return nil, gerror.NewCode(consts.ErrVideoSizeExceeded)
	}
	if err = domain.VerifyOwnedSafeMedia(ctx, uid, req.ObjectKey); err != nil {
		return nil, err
	}
	coverKey := req.ObjectKey + ".cover.jpg"
	if storage := storageOrNil(); storage != nil {
		if _, _, e := storage.Stat(ctx, coverKey); e != nil {
			coverKey = ""
		}
	}
	id, err := dao.UserVideos.Ctx(ctx).Data(g.Map{
		"user_id":    uid,
		"object_key": req.ObjectKey,
		"cover_key":  coverKey,
		"size_bytes": req.SizeBytes,
		"status":     "pending",
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &v1.AddVideoRes{ID: id, Status: "pending"}, nil
}

func (s *sUser) DeleteVideo(ctx context.Context, req *v1.DeleteVideoReq) (*v1.DeleteVideoRes, error) {
	uid := identity.From(ctx).ID
	var video *entity.UserVideos
	if err := dao.UserVideos.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&video); err != nil {
		return nil, err
	}
	if video == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	if video.UserId != uid {
		return nil, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	err := g.DB().Transaction(ctx, func(txCtx context.Context, _ gdb.TX) error {
		if _, e := dao.UserVideos.Ctx(txCtx).Where("id", req.ID).Data(g.Map{"deleted_at": time.Now(), "updated_at": time.Now()}).Update(); e != nil {
			return e
		}
		approvedCnt, e := dao.UserVideos.Ctx(txCtx).Where("user_id", uid).Where("status", "approved").WhereNull("deleted_at").Count()
		if e != nil {
			return e
		}
		if approvedCnt == 0 {
			_, e = dao.UserProfiles.Ctx(txCtx).Where("user_id", uid).Where("is_video_verified", true).Data(g.Map{
				"is_video_verified": false,
				"updated_at":        time.Now(),
			}).Update()
			return e
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeleteVideoRes{}, nil
}

func (s *sUser) PlayVideo(ctx context.Context, req *v1.PlayVideoReq) (*v1.PlayVideoRes, error) {
	uid := identity.From(ctx).ID
	var video *entity.UserVideos
	if err := dao.UserVideos.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Scan(&video); err != nil {
		return nil, err
	}
	if video == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	storage, err := providers.NewStorage()
	if err != nil {
		return nil, err
	}
	remaining := 0
	if video.UserId != uid {
		if video.Status != "approved" {
			return nil, gerror.NewCode(consts.ErrNotFound)
		}
		var targetUser *entity.Users
		if err = dao.Users.Ctx(ctx).Where("id", video.UserId).Scan(&targetUser); err != nil {
			return nil, err
		}
		if targetUser == nil || targetUser.Status != "active" {
			return nil, gerror.NewCode(consts.ErrNotFound)
		}
		byMe, byPeer, e := domain.IsBlockedEitherWay(ctx, uid, video.UserId)
		if e != nil {
			return nil, e
		}
		if byPeer {
			return nil, gerror.NewCode(consts.ErrBlockedByPeer)
		}
		if byMe {
			return nil, gerror.NewCode(consts.ErrInBlacklist)
		}
		var vp, tp *entity.UserProfiles
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&vp)
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", video.UserId).Scan(&tp)
		if vp != nil && tp != nil && vp.Sex != "" && tp.Sex != "" && vp.Sex == tp.Sex {
			return nil, gerror.NewCode(consts.ErrSameSexDetailForbidden)
		}
		resID := video.Id
		_, remaining, err = domain.ConsumeActionQuota(ctx, uid, video.UserId, "video", &resID)
		if err != nil {
			return nil, err
		}
	} else {
		var vp *entity.UserProfiles
		_ = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&vp)
		sex := ""
		if vp != nil {
			sex = vp.Sex
		}
		if q, e := domain.ComputeQuota(ctx, uid, sex); e == nil {
			remaining = q.VideoRemaining
		}
	}
	playURL, err := storage.PresignGet(ctx, video.ObjectKey)
	if err != nil {
		return nil, err
	}
	return &v1.PlayVideoRes{
		URL:       playURL,
		ExpiresAt: time.Now().Add(5 * time.Minute).Unix(),
		Remaining: remaining,
	}, nil
}

func (s *sUser) Follow(ctx context.Context, req *v1.FollowReq) (*v1.FollowRes, error) {
	uid := identity.From(ctx).ID
	if req.UserID == uid {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	var target *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", req.UserID).Scan(&target); err != nil {
		return nil, err
	}
	if target == nil || target.Status != "active" {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	byMe, byPeer, err := domain.IsBlockedEitherWay(ctx, uid, req.UserID)
	if err != nil {
		return nil, err
	}
	if byPeer {
		return nil, gerror.NewCode(consts.ErrBlockedByPeer)
	}
	if byMe {
		return nil, gerror.NewCode(consts.ErrInBlacklist)
	}
	_, err = g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO follows(user_id, target_user_id) VALUES($1,$2) ON CONFLICT (user_id, target_user_id) DO NOTHING`,
		uid, req.UserID)
	if err != nil {
		return nil, err
	}
	return &v1.FollowRes{}, nil
}

func (s *sUser) Unfollow(ctx context.Context, req *v1.UnfollowReq) (*v1.UnfollowRes, error) {
	uid := identity.From(ctx).ID
	_, err := dao.Follows.Ctx(ctx).Where("user_id", uid).Where("target_user_id", req.UserID).Delete()
	if err != nil {
		return nil, err
	}
	return &v1.UnfollowRes{}, nil
}

func (s *sUser) Following(ctx context.Context, req *v1.FollowingReq) (*v1.FollowingRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	total, err := dao.Follows.Ctx(ctx).Where("user_id", uid).Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Follows
	if err = dao.Follows.Ctx(ctx).Where("user_id", uid).OrderDesc("created_at, id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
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
	cards, err := domain.BuildUserCards(ctx, lat, lng, ids, storageOrNil())
	if err != nil {
		return nil, err
	}
	items := make([]shared.UserCard, 0, len(ids))
	for _, id := range ids {
		if c, ok := cards[id]; ok {
			items = append(items, c)
		}
	}
	return &v1.FollowingRes{Items: items, Total: total}, nil
}

func (s *sUser) Fans(ctx context.Context, req *v1.FansReq) (*v1.FansRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	total, err := dao.Follows.Ctx(ctx).Where("target_user_id", uid).Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Follows
	if err = dao.Follows.Ctx(ctx).Where("target_user_id", uid).OrderDesc("created_at, id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserId)
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, ids, storageOrNil())
	if err != nil {
		return nil, err
	}
	items := make([]shared.UserCard, 0, len(ids))
	for _, id := range ids {
		if c, ok := cards[id]; ok {
			items = append(items, c)
		}
	}
	return &v1.FansRes{Items: items, Total: total}, nil
}

func (s *sUser) Visitors(ctx context.Context, req *v1.VisitorsReq) (*v1.VisitorsRes, error) {
	uid := identity.From(ctx).ID
	visitorLock, err := configcenter.Decode[bool](ctx, "app.visitorAuthority")
	if err != nil {
		return nil, err
	}
	vipActive, svipActive, _, err := domain.ActiveMemberships(ctx, uid)
	if err != nil {
		return nil, err
	}
	fullAccess := !visitorLock || vipActive || svipActive

	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	total, err := dao.ProfileVisits.Ctx(ctx).Where("user_id", uid).Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.ProfileVisits
	if err = dao.ProfileVisits.Ctx(ctx).Where("user_id", uid).OrderDesc("last_visited_at, id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.VisitorUserId)
	}
	lat, lng, _, err := domain.ViewerCoords(ctx, uid)
	if err != nil {
		return nil, err
	}
	cards, err := domain.BuildUserCards(ctx, lat, lng, ids, storageOrNil())
	if err != nil {
		return nil, err
	}
	items := make([]v1.Visitor, 0, len(rows))
	for _, r := range rows {
		card := cards[r.VisitorUserId]
		if !fullAccess {
			// 非会员仅返回脱敏预览，不暴露访客身份与直达 ID
			card = shared.UserCard{
				UserID:   0,
				Avatar:   "",
				Nickname: "***",
				Sex:      card.Sex,
				Age:      card.Age,
				HeightCM: card.HeightCM,
				City:     card.City,
				IPRegion: card.IPRegion,
			}
		}
		var ts int64
		if r.LastVisitedAt != nil {
			ts = r.LastVisitedAt.Unix()
		}
		items = append(items, v1.Visitor{
			User:          card,
			VisitCount:    r.VisitCount,
			LastVisitedAt: ts,
		})
	}
	return &v1.VisitorsRes{
		Items:      items,
		Total:      total,
		FullAccess: fullAccess,
	}, nil
}

func (s *sUser) Interactions(ctx context.Context, req *v1.InteractionsReq) (*v1.InteractionsRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.VipUsageRecords.Ctx(ctx).Where("user_id", uid)
	if req.Action != "" {
		m = m.Where("action", req.Action)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.VipUsageRecords
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.UsageRecord, 0, len(rows))
	for _, r := range rows {
		dateStr := ""
		if r.UsageDate != nil {
			dateStr = r.UsageDate.Format("Y-m-d")
		}
		items = append(items, shared.UsageRecord{
			ID:           r.Id,
			UserID:       r.UserId,
			TargetUserID: r.TargetUserId,
			Action:       r.Action,
			UsageDate:    dateStr,
			Refunded:     r.Refunded,
		})
	}
	return &v1.InteractionsRes{Items: items, Total: total}, nil
}

func (s *sUser) Privacy(ctx context.Context, _ *v1.PrivacyReq) (*v1.PrivacyRes, error) {
	uid := identity.From(ctx).ID
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, svipActive, _, err := domain.ActiveMemberships(ctx, uid)
	if err != nil {
		return nil, err
	}
	return &v1.PrivacyRes{
		HideDistance:   prof.HideDistance,
		HideLocations:  prof.HideLocations,
		InvisibleVisit: prof.InvisibleVisit,
		Effective:      svipActive,
	}, nil
}

func (s *sUser) UpdatePrivacy(ctx context.Context, req *v1.UpdatePrivacyReq) (*v1.UpdatePrivacyRes, error) {
	uid := identity.From(ctx).ID
	_, svipActive, _, err := domain.ActiveMemberships(ctx, uid)
	if err != nil {
		return nil, err
	}
	if (req.HideDistance || req.HideLocations || req.InvisibleVisit) && !svipActive {
		return nil, gerror.NewCode(consts.ErrSvipRequired)
	}
	_, err = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Data(g.Map{
		"hide_distance":   req.HideDistance,
		"hide_locations":  req.HideLocations,
		"invisible_visit": req.InvisibleVisit,
		"updated_at":      time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	return &v1.UpdatePrivacyRes{}, nil
}
