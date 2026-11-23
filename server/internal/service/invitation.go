// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/invitation/v1"
)

type (
	IInvitation interface {
		List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error)
		Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error)
		Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error)
		Detail(ctx context.Context, req *v1.DetailReq) (*v1.DetailRes, error)
		Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error)
	}
)

var (
	localInvitation IInvitation
)

func Invitation() IInvitation {
	if localInvitation == nil {
		panic("implement not found for interface IInvitation, forgot register?")
	}
	return localInvitation
}

func RegisterInvitation(i IInvitation) {
	localInvitation = i
}
