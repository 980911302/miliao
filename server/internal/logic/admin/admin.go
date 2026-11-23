package admin

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/crypto/bcrypt"
	v1 "server/api/admin/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/identity"
	"server/internal/pkg/security"
	"server/internal/service"
)

type sAdmin struct{}

func init() { service.RegisterAdmin(&sAdmin{}) }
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
	_, e := dao.AdminUsers.Ctx(ctx).Where("id", identity.From(ctx).ID).Increment("token_version", 1)
	return &v1.LogoutRes{}, e
}
func (s *sAdmin) Dashboard(ctx context.Context, req *v1.DashboardReq) (*v1.DashboardRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UserDetail(ctx context.Context, req *v1.UserDetailReq) (*v1.UserDetailRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) DisableUser(ctx context.Context, req *v1.DisableUserReq) (*v1.DisableUserRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) EnableUser(ctx context.Context, req *v1.EnableUserReq) (*v1.EnableUserRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UserVerification(ctx context.Context, req *v1.UserVerificationReq) (*v1.UserVerificationRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UserMembership(ctx context.Context, req *v1.UserMembershipReq) (*v1.UserMembershipRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (*v1.UnbindWechatRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Products(ctx context.Context, req *v1.ProductsReq) (*v1.ProductsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (*v1.CreateProductRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (*v1.UpdateProductRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) TierConfigs(ctx context.Context, req *v1.TierConfigsReq) (*v1.TierConfigsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UpdateTier(ctx context.Context, req *v1.UpdateTierReq) (*v1.UpdateTierRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) ExportOrders(ctx context.Context, req *v1.ExportOrdersReq) (*v1.ExportOrdersRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Usage(ctx context.Context, req *v1.UsageReq) (*v1.UsageRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) RefundUsage(ctx context.Context, req *v1.RefundUsageReq) (*v1.RefundUsageRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) GrantQuota(ctx context.Context, req *v1.GrantQuotaReq) (*v1.GrantQuotaRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) ReviewVideo(ctx context.Context, req *v1.ReviewVideoReq) (*v1.ReviewVideoRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Moments(ctx context.Context, req *v1.MomentsReq) (*v1.MomentsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) RemoveMoments(ctx context.Context, req *v1.RemoveMomentsReq) (*v1.RemoveMomentsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Invitations(ctx context.Context, req *v1.InvitationsReq) (*v1.InvitationsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) RemoveInvitations(ctx context.Context, req *v1.RemoveInvitationsReq) (*v1.RemoveInvitationsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Messages(ctx context.Context, req *v1.MessagesReq) (*v1.MessagesRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Reports(ctx context.Context, req *v1.ReportsReq) (*v1.ReportsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) ResolveReport(ctx context.Context, req *v1.ResolveReportReq) (*v1.ResolveReportRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) BannedDevices(ctx context.Context, req *v1.BannedDevicesReq) (*v1.BannedDevicesRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UnbanDevice(ctx context.Context, req *v1.UnbanDeviceReq) (*v1.UnbanDeviceRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) CreateNews(ctx context.Context, req *v1.CreateNewsReq) (*v1.CreateNewsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UpdateNews(ctx context.Context, req *v1.UpdateNewsReq) (*v1.UpdateNewsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) DeleteNews(ctx context.Context, req *v1.DeleteNewsReq) (*v1.DeleteNewsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Configs(ctx context.Context, _ *v1.ConfigsReq) (*v1.ConfigsRes, error) {
	rows, e := configcenter.All(ctx, false)
	return &v1.ConfigsRes{Items: rows}, e
}
func (s *sAdmin) UpdateConfig(ctx context.Context, req *v1.UpdateConfigReq) (*v1.UpdateConfigRes, error) {
	entry, e := configcenter.Update(ctx, req.Key, req.Value, req.Revision)
	return &v1.UpdateConfigRes{Entry: entry}, e
}
func (s *sAdmin) Admins(ctx context.Context, req *v1.AdminsReq) (*v1.AdminsRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) CreateAdmin(ctx context.Context, req *v1.CreateAdminReq) (*v1.CreateAdminRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UpdateAdmin(ctx context.Context, req *v1.UpdateAdminReq) (*v1.UpdateAdminRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) Roles(ctx context.Context, req *v1.RolesReq) (*v1.RolesRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) CreateRole(ctx context.Context, req *v1.CreateRoleReq) (*v1.CreateRoleRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
func (s *sAdmin) UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (*v1.UpdateRoleRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
