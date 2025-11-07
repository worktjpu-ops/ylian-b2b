package service

import (
	"context"

	"yinglianai.com/internal/model/do"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IAccessHistory interface {
		List(ctx context.Context, in *do.AccessHistoryListInput) (out *do.AccessHistoryListOutput, err error)
		Add(ctx context.Context, in *do.AccessHistory) (lastInsertId int64, err error)
		OperateAccess(r *ghttp.Request)
	}
)

var (
	localAccessHistory IAccessHistory
)

func AccessHistory() IAccessHistory {
	if localAccessHistory == nil {
		panic("implement not found for interface IAccessHistory, forgot register?")
	}
	return localAccessHistory
}

func RegisterAccessHistory(i IAccessHistory) {
	localAccessHistory = i
}
