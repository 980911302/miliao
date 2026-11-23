package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"
	"math/big"
	v1 "server/api/auth/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/pkg/security"
	"server/internal/service"
	"strconv"
)

type sAuth struct{}

func init() { service.RegisterAuth(&sAuth{}) }
func (s *sAuth) SMS(ctx context.Context, req *v1.SMSReq) (*v1.SMSRes, error) {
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
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAuth) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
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
	p := identity.Principal{ID: u.Id, Audience: "app", TokenVersion: u.TokenVersion, DeviceID: req.DeviceID}
	token, expiry, e := security.Issue(p)
	if e != nil {
		return nil, e
	}
	_, e = dao.UserDevices.Ctx(ctx).Data(g.Map{"user_id": u.Id, "device_id": req.DeviceID}).OnConflict("user_id,device_id").Save()
	if e != nil {
		return nil, e
	}
	step, e := dao.UserProfiles.Ctx(ctx).Where("user_id", u.Id).Value("onboarding_step")
	if e != nil {
		return nil, e
	}
	return &v1.LoginRes{Token: token, ExpiresAt: expiry, UserID: u.Id, OnboardingStep: step.Int()}, nil
}
func (s *sAuth) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAuth) ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (*v1.ChangePasswordRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAuth) Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error) {
	p := identity.From(ctx)
	_, e := dao.Users.Ctx(ctx).Where("id", p.ID).Increment("token_version", 1)
	if e != nil {
		return nil, e
	}
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+strconv.FormatInt(p.ID, 10))
	return &v1.LogoutRes{}, nil
}
func (s *sAuth) Deactivate(ctx context.Context, req *v1.DeactivateReq) (*v1.DeactivateRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAuth) Device(ctx context.Context, req *v1.DeviceReq) (*v1.DeviceRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
