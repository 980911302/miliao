// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/verify/v1"
)

type (
	IVerify interface {
		Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error)
		FaceQuality(ctx context.Context, req *v1.FaceQualityReq) (*v1.FaceQualityRes, error)
		LivenessSession(ctx context.Context, req *v1.LivenessSessionReq) (*v1.LivenessSessionRes, error)
		RealPerson(ctx context.Context, req *v1.RealPersonReq) (*v1.RealPersonRes, error)
	}
)

var (
	localVerify IVerify
)

func Verify() IVerify {
	if localVerify == nil {
		panic("implement not found for interface IVerify, forgot register?")
	}
	return localVerify
}

func RegisterVerify(i IVerify) {
	localVerify = i
}
