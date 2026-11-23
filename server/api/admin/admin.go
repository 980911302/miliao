// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package admin

import (
	"context"

	"server/api/admin/v1"
)

type IAdminV1 interface {
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	Me(ctx context.Context, req *v1.MeReq) (res *v1.MeRes, err error)
	Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
	Dashboard(ctx context.Context, req *v1.DashboardReq) (res *v1.DashboardRes, err error)
	Users(ctx context.Context, req *v1.UsersReq) (res *v1.UsersRes, err error)
	UserDetail(ctx context.Context, req *v1.UserDetailReq) (res *v1.UserDetailRes, err error)
	DisableUser(ctx context.Context, req *v1.DisableUserReq) (res *v1.DisableUserRes, err error)
	EnableUser(ctx context.Context, req *v1.EnableUserReq) (res *v1.EnableUserRes, err error)
	UserVerification(ctx context.Context, req *v1.UserVerificationReq) (res *v1.UserVerificationRes, err error)
	UserMembership(ctx context.Context, req *v1.UserMembershipReq) (res *v1.UserMembershipRes, err error)
	UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (res *v1.UnbindWechatRes, err error)
	Products(ctx context.Context, req *v1.ProductsReq) (res *v1.ProductsRes, err error)
	CreateProduct(ctx context.Context, req *v1.CreateProductReq) (res *v1.CreateProductRes, err error)
	UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (res *v1.UpdateProductRes, err error)
	TierConfigs(ctx context.Context, req *v1.TierConfigsReq) (res *v1.TierConfigsRes, err error)
	UpdateTier(ctx context.Context, req *v1.UpdateTierReq) (res *v1.UpdateTierRes, err error)
	Orders(ctx context.Context, req *v1.OrdersReq) (res *v1.OrdersRes, err error)
	ExportOrders(ctx context.Context, req *v1.ExportOrdersReq) (res *v1.ExportOrdersRes, err error)
	Usage(ctx context.Context, req *v1.UsageReq) (res *v1.UsageRes, err error)
	RefundUsage(ctx context.Context, req *v1.RefundUsageReq) (res *v1.RefundUsageRes, err error)
	GrantQuota(ctx context.Context, req *v1.GrantQuotaReq) (res *v1.GrantQuotaRes, err error)
	Videos(ctx context.Context, req *v1.VideosReq) (res *v1.VideosRes, err error)
	ReviewVideo(ctx context.Context, req *v1.ReviewVideoReq) (res *v1.ReviewVideoRes, err error)
	Moments(ctx context.Context, req *v1.MomentsReq) (res *v1.MomentsRes, err error)
	RemoveMoments(ctx context.Context, req *v1.RemoveMomentsReq) (res *v1.RemoveMomentsRes, err error)
	Invitations(ctx context.Context, req *v1.InvitationsReq) (res *v1.InvitationsRes, err error)
	RemoveInvitations(ctx context.Context, req *v1.RemoveInvitationsReq) (res *v1.RemoveInvitationsRes, err error)
	Messages(ctx context.Context, req *v1.MessagesReq) (res *v1.MessagesRes, err error)
	Reports(ctx context.Context, req *v1.ReportsReq) (res *v1.ReportsRes, err error)
	ResolveReport(ctx context.Context, req *v1.ResolveReportReq) (res *v1.ResolveReportRes, err error)
	BannedDevices(ctx context.Context, req *v1.BannedDevicesReq) (res *v1.BannedDevicesRes, err error)
	UnbanDevice(ctx context.Context, req *v1.UnbanDeviceReq) (res *v1.UnbanDeviceRes, err error)
	News(ctx context.Context, req *v1.NewsReq) (res *v1.NewsRes, err error)
	CreateNews(ctx context.Context, req *v1.CreateNewsReq) (res *v1.CreateNewsRes, err error)
	UpdateNews(ctx context.Context, req *v1.UpdateNewsReq) (res *v1.UpdateNewsRes, err error)
	DeleteNews(ctx context.Context, req *v1.DeleteNewsReq) (res *v1.DeleteNewsRes, err error)
	Configs(ctx context.Context, req *v1.ConfigsReq) (res *v1.ConfigsRes, err error)
	UpdateConfig(ctx context.Context, req *v1.UpdateConfigReq) (res *v1.UpdateConfigRes, err error)
	Admins(ctx context.Context, req *v1.AdminsReq) (res *v1.AdminsRes, err error)
	CreateAdmin(ctx context.Context, req *v1.CreateAdminReq) (res *v1.CreateAdminRes, err error)
	UpdateAdmin(ctx context.Context, req *v1.UpdateAdminReq) (res *v1.UpdateAdminRes, err error)
	Roles(ctx context.Context, req *v1.RolesReq) (res *v1.RolesRes, err error)
	CreateRole(ctx context.Context, req *v1.CreateRoleReq) (res *v1.CreateRoleRes, err error)
	UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (res *v1.UpdateRoleRes, err error)
}
