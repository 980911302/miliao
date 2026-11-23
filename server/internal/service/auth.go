// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/auth/v1"
)

type (
	IAuth interface {
		SMS(ctx context.Context, req *v1.SMSReq) (*v1.SMSRes, error)
		Register(ctx context.Context, req *v1.RegisterReq) (*v1.RegisterRes, error)
		Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error)
		ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error)
		ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (*v1.ChangePasswordRes, error)
		Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error)
		Deactivate(ctx context.Context, req *v1.DeactivateReq) (*v1.DeactivateRes, error)
		Device(ctx context.Context, req *v1.DeviceReq) (*v1.DeviceRes, error)
	}
)

var (
	localAuth IAuth
)

func Auth() IAuth {
	if localAuth == nil {
		panic("implement not found for interface IAuth, forgot register?")
	}
	return localAuth
}

func RegisterAuth(i IAuth) {
	localAuth = i
}
