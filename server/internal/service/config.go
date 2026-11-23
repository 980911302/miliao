// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/config/v1"
)

type (
	IConfig interface {
		// Bootstrap 返回默认兜底的热更新配置骨架；Task 02/15 接入数据库/Redis 配置表后由此读取实时热值。
		Bootstrap(_ context.Context, _ *v1.BootstrapReq) (*v1.BootstrapRes, error)
	}
)

var (
	localConfig IConfig
)

func Config() IConfig {
	if localConfig == nil {
		panic("implement not found for interface IConfig, forgot register?")
	}
	return localConfig
}

func RegisterConfig(i IConfig) {
	localConfig = i
}
