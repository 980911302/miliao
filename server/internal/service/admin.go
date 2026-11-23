// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/admin/v1"
)

type (
	IAdmin interface {
		Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error)
		Me(ctx context.Context, _ *v1.MeReq) (*v1.MeRes, error)
		Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error)
		Dashboard(ctx context.Context, req *v1.DashboardReq) (*v1.DashboardRes, error)
		Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error)
		UserDetail(ctx context.Context, req *v1.UserDetailReq) (*v1.UserDetailRes, error)
		DisableUser(ctx context.Context, req *v1.DisableUserReq) (*v1.DisableUserRes, error)
		EnableUser(ctx context.Context, req *v1.EnableUserReq) (*v1.EnableUserRes, error)
		UserVerification(ctx context.Context, req *v1.UserVerificationReq) (*v1.UserVerificationRes, error)
		UserMembership(ctx context.Context, req *v1.UserMembershipReq) (*v1.UserMembershipRes, error)
		UnbindWechat(ctx context.Context, req *v1.UnbindWechatReq) (*v1.UnbindWechatRes, error)
		Products(ctx context.Context, req *v1.ProductsReq) (*v1.ProductsRes, error)
		CreateProduct(ctx context.Context, req *v1.CreateProductReq) (*v1.CreateProductRes, error)
		UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (*v1.UpdateProductRes, error)
		TierConfigs(ctx context.Context, req *v1.TierConfigsReq) (*v1.TierConfigsRes, error)
		UpdateTier(ctx context.Context, req *v1.UpdateTierReq) (*v1.UpdateTierRes, error)
		Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error)
		ExportOrders(ctx context.Context, req *v1.ExportOrdersReq) (*v1.ExportOrdersRes, error)
		Usage(ctx context.Context, req *v1.UsageReq) (*v1.UsageRes, error)
		RefundUsage(ctx context.Context, req *v1.RefundUsageReq) (*v1.RefundUsageRes, error)
		GrantQuota(ctx context.Context, req *v1.GrantQuotaReq) (*v1.GrantQuotaRes, error)
		Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error)
		ReviewVideo(ctx context.Context, req *v1.ReviewVideoReq) (*v1.ReviewVideoRes, error)
		Moments(ctx context.Context, req *v1.MomentsReq) (*v1.MomentsRes, error)
		RemoveMoments(ctx context.Context, req *v1.RemoveMomentsReq) (*v1.RemoveMomentsRes, error)
		Invitations(ctx context.Context, req *v1.InvitationsReq) (*v1.InvitationsRes, error)
		RemoveInvitations(ctx context.Context, req *v1.RemoveInvitationsReq) (*v1.RemoveInvitationsRes, error)
		Messages(ctx context.Context, req *v1.MessagesReq) (*v1.MessagesRes, error)
		Reports(ctx context.Context, req *v1.ReportsReq) (*v1.ReportsRes, error)
		ResolveReport(ctx context.Context, req *v1.ResolveReportReq) (*v1.ResolveReportRes, error)
		BannedDevices(ctx context.Context, req *v1.BannedDevicesReq) (*v1.BannedDevicesRes, error)
		UnbanDevice(ctx context.Context, req *v1.UnbanDeviceReq) (*v1.UnbanDeviceRes, error)
		News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error)
		CreateNews(ctx context.Context, req *v1.CreateNewsReq) (*v1.CreateNewsRes, error)
		UpdateNews(ctx context.Context, req *v1.UpdateNewsReq) (*v1.UpdateNewsRes, error)
		DeleteNews(ctx context.Context, req *v1.DeleteNewsReq) (*v1.DeleteNewsRes, error)
		Configs(ctx context.Context, _ *v1.ConfigsReq) (*v1.ConfigsRes, error)
		UpdateConfig(ctx context.Context, req *v1.UpdateConfigReq) (*v1.UpdateConfigRes, error)
		Admins(ctx context.Context, req *v1.AdminsReq) (*v1.AdminsRes, error)
		CreateAdmin(ctx context.Context, req *v1.CreateAdminReq) (*v1.CreateAdminRes, error)
		UpdateAdmin(ctx context.Context, req *v1.UpdateAdminReq) (*v1.UpdateAdminRes, error)
		Roles(ctx context.Context, req *v1.RolesReq) (*v1.RolesRes, error)
		CreateRole(ctx context.Context, req *v1.CreateRoleReq) (*v1.CreateRoleRes, error)
		UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (*v1.UpdateRoleRes, error)
	}
)

var (
	localAdmin IAdmin
)

func Admin() IAdmin {
	if localAdmin == nil {
		panic("implement not found for interface IAdmin, forgot register?")
	}
	return localAdmin
}

func RegisterAdmin(i IAdmin) {
	localAdmin = i
}
