// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package auth

import (
	"context"

	"server/api/auth/v1"
)

type IAuthV1 interface {
	SMS(ctx context.Context, req *v1.SMSReq) (res *v1.SMSRes, err error)
	Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error)
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (res *v1.ResetPasswordRes, err error)
	ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (res *v1.ChangePasswordRes, err error)
	Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
	Deactivate(ctx context.Context, req *v1.DeactivateReq) (res *v1.DeactivateRes, err error)
	Device(ctx context.Context, req *v1.DeviceReq) (res *v1.DeviceRes, err error)
}
