package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	v1 "server/api/admin/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	imlogic "server/internal/logic/im"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/pkg/security"
	"server/internal/service"
)

type sAdmin struct{}

func init() { service.RegisterAdmin(&sAdmin{}) }

func storageOrNil() providers.ObjectStorage {
	s, err := providers.NewStorage()
	if err != nil {
		return nil
	}
	return s
}

func auditLog(ctx context.Context, action, resource string, detail any) error {
	raw, _ := json.Marshal(detail)
	_, err := g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO admin_audit_logs(admin_id, action, resource, detail) VALUES($1,$2,$3,$4::jsonb)`,
		identity.From(ctx).ID, action, resource, string(raw))
	return err
}

func buildAdminFullProfile(ctx context.Context, userID int64) (shared.Profile, error) {
	storage := storageOrNil()
	cards, err := domain.BuildUserCards(ctx, nil, nil, []int64{userID}, storage)
	if err != nil {
		return shared.Profile{}, err
	}
	card := cards[userID]
	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", userID).Scan(&prof); err != nil {
		return shared.Profile{}, err
	}
	if prof == nil {
		return shared.Profile{UserCard: card}, nil
	}
	var tags []string
	if prof.PortraitTags != "" {
		_ = json.Unmarshal([]byte(prof.PortraitTags), &tags)
	}
	if tags == nil {
		tags = []string{}
	}
	bday := ""
	if prof.Birthday != nil && !prof.Birthday.IsZero() {
		bday = prof.Birthday.Format("Y-m-d")
	}

	var photoRows []entity.UserPhotos
	_ = dao.UserPhotos.Ctx(ctx).Where("user_id", userID).WhereNull("deleted_at").OrderDesc("id").Scan(&photoRows)
	photos := make([]shared.Photo, 0, len(photoRows))
	for _, pr := range photoRows {
		photos = append(photos, shared.Photo{
			ID:          pr.Id,
			URL:         domain.PresignURL(ctx, storage, pr.ObjectKey),
			FaceMatched: pr.IsFaceMatched,
		})
	}
	var locRows []entity.UserLocations
	_ = dao.UserLocations.Ctx(ctx).Where("user_id", userID).OrderDesc("created_at, id").Scan(&locRows)
	seen := map[string]bool{}
	locs := make([]shared.Location, 0, len(locRows))
	for _, lr := range locRows {
		if lr.City == "" || seen[lr.City] {
			continue
		}
		seen[lr.City] = true
		var ts int64
		if lr.CreatedAt != nil {
			ts = lr.CreatedAt.Unix()
		}
		locs = append(locs, shared.Location{City: lr.City, Address: lr.Address, VisitedAt: ts})
	}
	followCnt, _ := dao.Follows.Ctx(ctx).Where("user_id", userID).Count()
	fanCnt, _ := dao.Follows.Ctx(ctx).Where("target_user_id", userID).Count()
	likeVal, _ := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) FROM moment_likes ml JOIN moments m ON m.id=ml.moment_id WHERE m.user_id=$1 AND m.deleted_at IS NULL`, userID)

	return shared.Profile{
		UserCard:       card,
		Birthday:       bday,
		Province:       prof.Province,
		Occupation:     prof.Occupation,
		Relationship:   prof.Relationship,
		Signature:      prof.Signature,
		PortraitTags:   tags,
		WechatMasked:   prof.Wechat,
		FollowCount:    followCnt,
		FanCount:       fanCnt,
		LikeCount:      likeVal.Int(),
		Photos:         photos,
		Locations:      locs,
		OnboardingStep: prof.OnboardingStep,
	}, nil
}

func (s *sAdmin) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	var u *entity.AdminUsers
	if e := dao.AdminUsers.Ctx(ctx).Where("username", req.Username).Scan(&u); e != nil {
		return nil, e
	}
	if u == nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, gerror.NewCode(consts.ErrInvalidCredentials)
	}
	if u.Status != "active" {
		return nil, gerror.NewCode(consts.ErrAccountDisabled)
	}
	role, e := dao.AdminRoles.Ctx(ctx).Where("id", u.RoleId).One()
	if e != nil {
		return nil, e
	}
	var permissions []string
	if e = json.Unmarshal([]byte(role["permissions"].String()), &permissions); e != nil {
		return nil, e
	}
	token, expiry, e := security.Issue(identity.Principal{ID: u.Id, Audience: "admin", TokenVersion: u.TokenVersion})
	if e != nil {
		return nil, e
	}
	return &v1.LoginRes{Token: token, ExpiresAt: expiry, Permissions: permissions}, nil
}

func (s *sAdmin) Me(ctx context.Context, _ *v1.MeReq) (*v1.MeRes, error) {
	p := identity.From(ctx)
	var u *entity.AdminUsers
	if e := dao.AdminUsers.Ctx(ctx).Where("id", p.ID).Scan(&u); e != nil {
		return nil, e
	}
	return &v1.MeRes{Admin: shared.AdminUser{ID: u.Id, Username: u.Username, RoleID: u.RoleId, Status: u.Status}, Permissions: p.Permissions}, nil
}

func (s *sAdmin) Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error) {
	id := identity.From(ctx).ID
	_, e := dao.AdminUsers.Ctx(ctx).Where("id", id).Increment("token_version", 1)
	_, _ = g.Redis().Do(ctx, "DEL", fmt.Sprintf("miliao:token_version:admin:%d", id))
	return &v1.LogoutRes{}, e
}

func (s *sAdmin) Dashboard(ctx context.Context, _ *v1.DashboardReq) (*v1.DashboardRes, error) {
	rechargeVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT COALESCE(SUM(price_fen),0) FROM orders WHERE status='paid'`)
	if err != nil {
		return nil, err
	}
	regVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) FROM users WHERE status<>'deleted'`)
	if err != nil {
		return nil, err
	}
	onlineVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) FROM users WHERE status='active' AND last_active_at >= now() - interval '5 minutes'`)
	if err != nil {
		return nil, err
	}
	rechargeFen := rechargeVal.Int64()
	regCount := regVal.Int64()
	arpu := 0.0
	if regCount > 0 {
		arpu = float64(rechargeFen) / float64(regCount)
	}

	var recentLoginUsers, recentRegUsers []entity.Users
	_ = dao.Users.Ctx(ctx).Where("status", "active").WhereNotNull("last_login_at").OrderDesc("last_login_at").Limit(10).Scan(&recentLoginUsers)
	_ = dao.Users.Ctx(ctx).OrderDesc("created_at, id").Limit(10).Scan(&recentRegUsers)

	loginIDs := make([]int64, 0, len(recentLoginUsers))
	for _, u := range recentLoginUsers {
		loginIDs = append(loginIDs, u.Id)
	}
	regIDs := make([]int64, 0, len(recentRegUsers))
	for _, u := range recentRegUsers {
		regIDs = append(regIDs, u.Id)
	}
	storage := storageOrNil()
	loginCards, _ := domain.BuildUserCards(ctx, nil, nil, loginIDs, storage)
	regCards, _ := domain.BuildUserCards(ctx, nil, nil, regIDs, storage)

	recentLogins := make([]shared.UserCard, 0, len(loginIDs))
	for _, id := range loginIDs {
		if c, ok := loginCards[id]; ok {
			recentLogins = append(recentLogins, c)
		}
	}
	recentRegs := make([]shared.UserCard, 0, len(regIDs))
	for _, id := range regIDs {
		if c, ok := regCards[id]; ok {
			recentRegs = append(recentRegs, c)
		}
	}

	var paidOrders []entity.Orders
	_ = dao.Orders.Ctx(ctx).Where("status", "paid").OrderDesc("paid_at, id").Limit(10).Scan(&paidOrders)
	recentOrders := make([]shared.Order, 0, len(paidOrders))
	for _, o := range paidOrders {
		recentOrders = append(recentOrders, toSharedOrder(o))
	}

	return &v1.DashboardRes{
		RechargeFen:         rechargeFen,
		RegisteredCount:     regCount,
		ARPUFen:             arpu,
		OnlineCount:         onlineVal.Int64(),
		RecentLogins:        recentLogins,
		RecentRegistrations: recentRegs,
		RecentOrders:        recentOrders,
	}, nil
}

func (s *sAdmin) Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error) {
	whereParts := []string{"1=1"}
	var args []any
	argIdx := 1

	if req.UserID > 0 {
		whereParts = append(whereParts, fmt.Sprintf("u.id = $%d", argIdx))
		args = append(args, req.UserID)
		argIdx++
	}
	if strings.TrimSpace(req.Phone) != "" {
		whereParts = append(whereParts, fmt.Sprintf("u.phone ILIKE $%d", argIdx))
		args = append(args, "%"+strings.TrimSpace(req.Phone)+"%")
		argIdx++
	}
	if strings.TrimSpace(req.Nickname) != "" {
		whereParts = append(whereParts, fmt.Sprintf("p.nickname ILIKE $%d", argIdx))
		args = append(args, "%"+strings.TrimSpace(req.Nickname)+"%")
		argIdx++
	}
	if req.Status != "" {
		whereParts = append(whereParts, fmt.Sprintf("u.status = $%d", argIdx))
		args = append(args, req.Status)
		argIdx++
	}
	if req.RegisteredFrom != "" {
		whereParts = append(whereParts, fmt.Sprintf("u.created_at >= $%d::timestamptz", argIdx))
		args = append(args, req.RegisteredFrom)
		argIdx++
	}
	if req.RegisteredTo != "" {
		whereParts = append(whereParts, fmt.Sprintf("u.created_at <= ($%d::date + interval '1 day')", argIdx))
		args = append(args, req.RegisteredTo)
		argIdx++
	}

	fromSQL := `FROM users u LEFT JOIN user_profiles p ON p.user_id = u.id WHERE ` + strings.Join(whereParts, " AND ")
	totalVal, err := g.DB().Ctx(ctx).GetValue(ctx, `SELECT count(*) `+fromSQL, args...)
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	rows, err := g.DB().Ctx(ctx).GetAll(ctx,
		`SELECT u.* `+fromSQL+fmt.Sprintf(` ORDER BY u.id DESC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1),
		queryArgs...)
	if err != nil {
		return nil, err
	}

	items := make([]v1.AdminAppUser, 0, len(rows))
	for _, r := range rows {
		var u entity.Users
		if e := r.Struct(&u); e != nil {
			return nil, e
		}
		prof, e := buildAdminFullProfile(ctx, u.Id)
		if e != nil {
			return nil, e
		}
		var regAt int64
		if u.CreatedAt != nil {
			regAt = u.CreatedAt.Unix()
		}
		items = append(items, v1.AdminAppUser{
			Profile:      prof,
			Phone:        u.Phone,
			Status:       u.Status,
			RegisteredAt: regAt,
		})
	}
	return &v1.UsersRes{Items: items, Total: totalVal.Int()}, nil
}

func (s *sAdmin) UserDetail(ctx context.Context, req *v1.UserDetailReq) (*v1.UserDetailRes, error) {
	var u *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", req.UserID).Scan(&u); err != nil {
		return nil, err
	}
	if u == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	prof, err := buildAdminFullProfile(ctx, u.Id)
	if err != nil {
		return nil, err
	}
	var devRows []entity.UserDevices
	_ = dao.UserDevices.Ctx(ctx).Where("user_id", u.Id).Scan(&devRows)
	devices := make([]string, 0, len(devRows))
	for _, d := range devRows {
		devices = append(devices, d.DeviceId)
	}
	return &v1.UserDetailRes{
		Profile: prof,
		Phone:   u.Phone,
		Status:  u.Status,
		LastIP:  u.LastIp,
		Devices: devices,
	}, nil
}

func (s *sAdmin) DisableUser(ctx context.Context, req *v1.DisableUserReq) (*v1.DisableUserRes, error) {
	adminID := identity.From(ctx).ID
	err := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		var u *entity.Users
		if e := dao.Users.Ctx(txCtx).Where("id", req.UserID).Scan(&u); e != nil {
			return e
		}
		if u == nil {
			return gerror.NewCode(consts.ErrNotFound)
		}
		if _, e := dao.Users.Ctx(txCtx).Where("id", req.UserID).Data(g.Map{
			"status":        "disabled",
			"token_version": gdb.Raw("token_version + 1"),
			"updated_at":    time.Now(),
		}).Update(); e != nil {
			return e
		}
		// 联动封禁该账号关联的所有设备码
		_, e := tx.Exec(`
			INSERT INTO banned_devices(device_id, reason, admin_id)
			SELECT device_id, $1, $2 FROM user_devices WHERE user_id=$3
			ON CONFLICT (device_id) DO NOTHING
		`, req.Reason, adminID, req.UserID)
		if e != nil {
			return e
		}
		return auditLog(txCtx, "user.disable", fmt.Sprintf("user:%d", req.UserID), map[string]any{"reason": req.Reason})
	})
	if err != nil {
		return nil, err
	}
	idStr := fmt.Sprintf("%d", req.UserID)
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+idStr, "miliao:online:"+idStr)
	imlogic.DefaultHub.KickUser(req.UserID, "ACCOUNT_DISABLED", "账号已被管理员停用")
	return &v1.DisableUserRes{}, nil
}

func (s *sAdmin) EnableUser(ctx context.Context, req *v1.EnableUserReq) (*v1.EnableUserRes, error) {
	var u *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", req.UserID).Scan(&u); err != nil {
		return nil, err
	}
	if u == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err := dao.Users.Ctx(ctx).Where("id", req.UserID).Data(g.Map{
		"status":     "active",
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "user.enable", fmt.Sprintf("user:%d", req.UserID), map[string]any{})
	return &v1.EnableUserRes{}, nil
}

func (s *sAdmin) UserVerification(ctx context.Context, req *v1.UserVerificationReq) (*v1.UserVerificationRes, error) {
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", req.UserID).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err := dao.UserProfiles.Ctx(ctx).Where("user_id", req.UserID).Data(g.Map{
		"is_real_person_verified": req.RealPerson,
		"is_album_verified":       req.Album,
		"is_video_verified":       req.Video,
		"updated_at":              time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "user.verifications", fmt.Sprintf("user:%d", req.UserID), req)
	return &v1.UserVerificationRes{}, nil
}

func (s *sAdmin) UserMembership(ctx context.Context, req *v1.UserMembershipReq) (*v1.UserMembershipRes, error) {
	if !req.IsPermanent && req.ExpiresAt <= 0 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	cnt, err := dao.Users.Ctx(ctx).Where("id", req.UserID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	var exp *time.Time
	if !req.IsPermanent {
		t := time.Unix(req.ExpiresAt, 0)
		exp = &t
	}
	_, err = g.DB().Ctx(ctx).Exec(ctx, `
		INSERT INTO user_memberships(user_id, tier, is_permanent, expires_at)
		VALUES($1,$2,$3,$4)
		ON CONFLICT (user_id, tier)
		DO UPDATE SET is_permanent=EXCLUDED.is_permanent, expires_at=EXCLUDED.expires_at, updated_at=now()
	`, req.UserID, req.Tier, req.IsPermanent, exp)
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "user.membership", fmt.Sprintf("user:%d:%s", req.UserID, req.Tier), req)
	return &v1.UserMembershipRes{}, nil
}

func (s *sAdmin) UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (*v1.UnbindWechatRes, error) {
	cnt, err := dao.UserProfiles.Ctx(ctx).Where("user_id", req.UserID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err = dao.UserProfiles.Ctx(ctx).Where("user_id", req.UserID).Data(g.Map{
		"wechat":     "",
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "user.unbind_wechat", fmt.Sprintf("user:%d", req.UserID), map[string]any{"reason": req.Reason})
	return &v1.UnbindWechatRes{}, nil
}

func (s *sAdmin) Configs(ctx context.Context, _ *v1.ConfigsReq) (*v1.ConfigsRes, error) {
	rows, e := configcenter.All(ctx, false)
	return &v1.ConfigsRes{Items: rows}, e
}

func (s *sAdmin) UpdateConfig(ctx context.Context, req *v1.UpdateConfigReq) (*v1.UpdateConfigRes, error) {
	entry, e := configcenter.Update(ctx, req.Key, req.Value, req.Revision)
	return &v1.UpdateConfigRes{Entry: entry}, e
}
