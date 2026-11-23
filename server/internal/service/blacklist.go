// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/blacklist/v1"
)

type (
	IBlacklist interface {
		List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error)
		Add(ctx context.Context, req *v1.AddReq) (*v1.AddRes, error)
		Remove(ctx context.Context, req *v1.RemoveReq) (*v1.RemoveRes, error)
	}
)

var (
	localBlacklist IBlacklist
)

func Blacklist() IBlacklist {
	if localBlacklist == nil {
		panic("implement not found for interface IBlacklist, forgot register?")
	}
	return localBlacklist
}

func RegisterBlacklist(i IBlacklist) {
	localBlacklist = i
}
