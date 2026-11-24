package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	v1 "server/api/auth/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	imlogic "server/internal/logic/im"
	"server/internal/model/entity"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/pkg/security"
	"server/internal/service"
)

type sAuth struct{}

func init() { service.RegisterAuth(&sAuth{}) }

func ensureDeviceNotBanned(ctx context.Context, deviceID string) error {
	if strings.TrimSpace(deviceID) == "" {
		return gerror.NewCode(consts.ErrInvalidParam)
	}
	n, err := dao.BannedDevices.Ctx(ctx).Where("device_id", deviceID).Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return gerror.NewCode(consts.ErrDeviceBanned)
	}
	return nil
}

func verifySMSCode(ctx context.Context, purpose, phone, code string) error {
	key := "miliao:sms:" + purpose + ":" + phone
	v, err := g.Redis().Do(ctx, "GET", key)
	if err != nil {
		return err
	}
	if v.IsNil() || v.String() != code {
		return gerror.NewCode(consts.ErrSmsCodeInvalid)
	}
	_, _ = g.Redis().Do(ctx, "DEL", key)
	return nil
}

func (s *sAuth) SMS(ctx context.Context, req *v1.SMSReq) (*v1.SMSRes, error) {
	if err := ensureDeviceNotBanned(ctx, req.DeviceID); err != nil {
		return nil, err
	}
	lock, e := g.Redis().Do(ctx, "SET", "miliao:sms_rate:"+req.Phone, "1", "NX", "EX", 60)
	if e != nil {
		return nil, e
	}
	if lock.IsNil() {
		return nil, gerror.NewCode(consts.ErrTooManyRequests)
	}
	n, e := rand.Int(rand.Reader, big.NewInt(10000))
	if e != nil {
		return nil, e
	}
	code := fmt.Sprintf("%04d", n.Int64())
	raw, e := configcenter.Get(ctx, "app.smsTemplate")
	if e != nil {
		return nil, e
	}
	var template struct {
		SignName     string `json:"signName"`
		TemplateCode string `json:"templateCode"`
	}
	if e = json.Unmarshal(raw, &template); e != nil {
		return nil, e
	}
	provider, e := providers.NewSMS()
	if e != nil {
		return nil, e
	}
	if e = provider.Send(ctx, providers.SMSRequest{Phone: req.Phone, Code: code, SignName: template.SignName, TemplateCode: template.TemplateCode}); e != nil {
		return nil, e
	}
	_, e = g.Redis().Do(ctx, "SET", "miliao:sms:"+req.Purpose+":"+req.Phone, code, "EX", 300)
	if e != nil {
		return nil, e
	}
	return &v1.SMSRes{RetryAfter: 60}, nil
}

func (s *sAuth) Register(ctx context.Context, req *v1.RegisterReq) (*v1.RegisterRes, error) {
	if !req.AgreeTerms {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	if err := ensureDeviceNotBanned(ctx, req.DeviceID); err != nil {
		return nil, err
	}
	if err := verifySMSCode(ctx, "register", req.Phone, req.Code); err != nil {
		return nil, err
	}
	cnt, err := dao.Users.Ctx(ctx).Where("phone", req.Phone).Count()
	if err != nil {
		return nil, err
	}
	if cnt > 0 {
		return nil, gerror.NewCode(consts.ErrAccountAlreadyExists)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	clientIP := identity.ClientIP(ctx)
	region, _ := providers.NewIPGeo().Lookup(ctx, clientIP)

	var userID int64
	err = g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		now := time.Now()
		uData := g.Map{
			"phone":          req.Phone,
			"password_hash":  string(hash),
			"status":         "active",
			"token_version":  1,
			"last_login_at":  now,
			"last_active_at": now,
			"ip_region":      region,
		}
		if clientIP != "" {
			uData["last_ip"] = clientIP
		}
		id, e := dao.Users.Ctx(txCtx).Data(uData).InsertAndGetId()
		if e != nil {
			if strings.Contains(strings.ToLower(e.Error()), "duplicate") || strings.Contains(e.Error(), "23505") {
				return gerror.NewCode(consts.ErrAccountAlreadyExists)
			}
			return e
		}
		userID = id
		if _, e = dao.UserProfiles.Ctx(txCtx).Data(g.Map{"user_id": userID, "onboarding_step": 0}).Insert(); e != nil {
			return e
		}
		_, e = tx.Exec(`INSERT INTO user_devices(user_id, device_id, platform, last_active_at) VALUES($1,$2,'harmonyos',now()) ON CONFLICT (user_id, device_id) DO UPDATE SET last_active_at=now(), updated_at=now()`, userID, req.DeviceID)
		return e
	})
	if err != nil {
		return nil, err
	}
	token, expiry, err := security.Issue(identity.Principal{ID: userID, Audience: "app", TokenVersion: 1, DeviceID: req.DeviceID})
	if err != nil {
		return nil, err
	}
	return &v1.RegisterRes{Token: token, ExpiresAt: expiry, UserID: userID, OnboardingStep: 0}, nil
}

func (s *sAuth) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	if !req.AgreeTerms {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	if err := ensureDeviceNotBanned(ctx, req.DeviceID); err != nil {
		return nil, err
	}
	var u *entity.Users
	if e := dao.Users.Ctx(ctx).Where("phone", req.Phone).Scan(&u); e != nil {
		return nil, e
	}
	if u == nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, gerror.NewCode(consts.ErrInvalidCredentials)
	}
	if u.Status != "active" {
		return nil, gerror.NewCode(consts.ErrAccountDisabled)
	}
	clientIP := identity.ClientIP(ctx)
	region, _ := providers.NewIPGeo().Lookup(ctx, clientIP)
	now := time.Now()
	upd := g.Map{"last_login_at": now, "last_active_at": now}
	if region != "" {
		upd["ip_region"] = region
	}
	if clientIP != "" {
		upd["last_ip"] = clientIP
	}
	if _, e := dao.Users.Ctx(ctx).Where("id", u.Id).Data(upd).Update(); e != nil {
		return nil, e
	}

	p := identity.Principal{ID: u.Id, Audience: "app", TokenVersion: u.TokenVersion, DeviceID: req.DeviceID}
	token, expiry, e := security.Issue(p)
	if e != nil {
		return nil, e
	}
	if _, e = g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO user_devices(user_id, device_id, platform, last_active_at) VALUES($1,$2,'harmonyos',now()) ON CONFLICT (user_id, device_id) DO UPDATE SET last_active_at=now(), updated_at=now()`,
		u.Id, req.DeviceID); e != nil {
		return nil, e
	}
	_, _ = g.Redis().Do(ctx, "SET", "miliao:online:"+strconv.FormatInt(u.Id, 10), "1", "EX", 300)
	step, e := dao.UserProfiles.Ctx(ctx).Where("user_id", u.Id).Value("onboarding_step")
	if e != nil {
		return nil, e
	}
	return &v1.LoginRes{Token: token, ExpiresAt: expiry, UserID: u.Id, OnboardingStep: step.Int()}, nil
}

func (s *sAuth) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error) {
	if err := ensureDeviceNotBanned(ctx, req.DeviceID); err != nil {
		return nil, err
	}
	if err := verifySMSCode(ctx, "reset", req.Phone, req.Code); err != nil {
		return nil, err
	}
	var u *entity.Users
	if err := dao.Users.Ctx(ctx).Where("phone", req.Phone).Scan(&u); err != nil {
		return nil, err
	}
	if u == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	if u.Status != "active" {
		return nil, gerror.NewCode(consts.ErrAccountDisabled)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	_, err = dao.Users.Ctx(ctx).Where("id", u.Id).Data(g.Map{
		"password_hash": string(hash),
		"token_version": gdb.Raw("token_version + 1"),
		"updated_at":    time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+strconv.FormatInt(u.Id, 10))
	return &v1.ResetPasswordRes{}, nil
}

func (s *sAuth) ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (*v1.ChangePasswordRes, error) {
	p := identity.From(ctx)
	var u *entity.Users
	if err := dao.Users.Ctx(ctx).Where("id", p.ID).Scan(&u); err != nil {
		return nil, err
	}
	if u == nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.OldPassword)) != nil {
		return nil, gerror.NewCode(consts.ErrInvalidCredentials)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	_, err = dao.Users.Ctx(ctx).Where("id", p.ID).Data(g.Map{
		"password_hash": string(hash),
		"token_version": gdb.Raw("token_version + 1"),
		"updated_at":    time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+strconv.FormatInt(p.ID, 10))
	return &v1.ChangePasswordRes{}, nil
}

func (s *sAuth) Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error) {
	p := identity.From(ctx)
	_, e := dao.Users.Ctx(ctx).Where("id", p.ID).Increment("token_version", 1)
	if e != nil {
		return nil, e
	}
	idStr := strconv.FormatInt(p.ID, 10)
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+idStr, "miliao:online:"+idStr)
	return &v1.LogoutRes{}, nil
}

func (s *sAuth) Deactivate(ctx context.Context, req *v1.DeactivateReq) (*v1.DeactivateRes, error) {
	p := identity.From(ctx)
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", p.ID).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil || strings.TrimSpace(prof.Nickname) == "" || strings.TrimSpace(req.Nickname) != prof.Nickname {
		return nil, gerror.NewCode(consts.ErrNicknameMismatch)
	}
	_, err := dao.Users.Ctx(ctx).Where("id", p.ID).Data(g.Map{
		"status":        "deleted",
		"token_version": gdb.Raw("token_version + 1"),
		"updated_at":    time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	idStr := strconv.FormatInt(p.ID, 10)
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+idStr, "miliao:online:"+idStr)
	imlogic.DefaultHub.KickUser(p.ID, "ACCOUNT_DELETED", "账号已注销")
	kickPayload, _ := json.Marshal(map[string]any{"userId": p.ID, "reason": "ACCOUNT_DELETED", "message": "账号已注销"})
	_, _ = g.Redis().Do(ctx, "PUBLISH", "miliao:im:kick", string(kickPayload))
	return &v1.DeactivateRes{}, nil
}

func (s *sAuth) Device(ctx context.Context, req *v1.DeviceReq) (*v1.DeviceRes, error) {
	p := identity.From(ctx)
	if err := ensureDeviceNotBanned(ctx, req.DeviceID); err != nil {
		return nil, err
	}
	_, err := g.DB().Ctx(ctx).Exec(ctx,
		`INSERT INTO user_devices(user_id, device_id, push_token, platform, last_active_at) VALUES($1,$2,$3,'harmonyos',now())
		 ON CONFLICT (user_id, device_id) DO UPDATE SET push_token=EXCLUDED.push_token, last_active_at=now(), updated_at=now()`,
		p.ID, req.DeviceID, req.PushToken)
	if err != nil {
		return nil, err
	}
	return &v1.DeviceRes{}, nil
}
