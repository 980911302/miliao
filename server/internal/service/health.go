// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/health/v1"
)

type (
	IHealth interface {
		Health(ctx context.Context, _ *v1.HealthReq) (*v1.HealthRes, error)
	}
)

var (
	localHealth IHealth
)

func Health() IHealth {
	if localHealth == nil {
		panic("implement not found for interface IHealth, forgot register?")
	}
	return localHealth
}

func RegisterHealth(i IHealth) {
	localHealth = i
}
