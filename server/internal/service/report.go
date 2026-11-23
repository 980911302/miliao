// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/report/v1"
)

type (
	IReport interface {
		Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error)
		Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error)
	}
)

var (
	localReport IReport
)

func Report() IReport {
	if localReport == nil {
		panic("implement not found for interface IReport, forgot register?")
	}
	return localReport
}

func RegisterReport(i IReport) {
	localReport = i
}
