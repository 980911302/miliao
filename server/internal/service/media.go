// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/media/v1"
)

type (
	IMedia interface {
		Presign(ctx context.Context, req *v1.PresignReq) (*v1.PresignRes, error)
		Complete(ctx context.Context, req *v1.CompleteReq) (*v1.CompleteRes, error)
	}
)

var (
	localMedia IMedia
)

func Media() IMedia {
	if localMedia == nil {
		panic("implement not found for interface IMedia, forgot register?")
	}
	return localMedia
}

func RegisterMedia(i IMedia) {
	localMedia = i
}
