package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	ICrontabBase interface {
		CancelOverdueOrderJob(ctx context.Context)
		SettlementOrderJob(ctx context.Context)
		CleanExcelErrReportJob(ctx context.Context)
		Find(ctx context.Context, in *do.CrontabBaseListInput) (out []*entity.CrontabBase, err error)
		List(ctx context.Context, in *do.CrontabBaseListInput) (out *do.CrontabBaseListOutput, err error)
		Add(ctx context.Context, in *do.CrontabBase) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.CrontabBase) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localCrontabBase ICrontabBase
)

func CrontabBase() ICrontabBase {
	if localCrontabBase == nil {
		panic("implement not found for interface ICrontabBase, forgot register?")
	}
	return localCrontabBase
}

func RegisterCrontabBase(i ICrontabBase) {
	localCrontabBase = i
}
