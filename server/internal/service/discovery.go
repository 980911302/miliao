// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/discovery/v1"
)

type (
	IDiscovery interface {
		Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error)
	}
)

var (
	localDiscovery IDiscovery
)

func Discovery() IDiscovery {
	if localDiscovery == nil {
		panic("implement not found for interface IDiscovery, forgot register?")
	}
	return localDiscovery
}

func RegisterDiscovery(i IDiscovery) {
	localDiscovery = i
}
