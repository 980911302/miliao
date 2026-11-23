// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "server/api/location/v1"
)

type (
	ILocation interface {
		Report(ctx context.Context, req *v1.ReportReq) (*v1.ReportRes, error)
		History(ctx context.Context, req *v1.HistoryReq) (*v1.HistoryRes, error)
		POISearch(ctx context.Context, req *v1.POISearchReq) (*v1.POISearchRes, error)
		Cities(ctx context.Context, req *v1.CitiesReq) (*v1.CitiesRes, error)
	}
)

var (
	localLocation ILocation
)

func Location() ILocation {
	if localLocation == nil {
		panic("implement not found for interface ILocation, forgot register?")
	}
	return localLocation
}

func RegisterLocation(i ILocation) {
	localLocation = i
}
