package service

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	ILogAction interface {
		List(ctx context.Context, in *model.LogActionListInput) (out *model.LogActionListOutput, err error)
		GetRelatedList(ctx context.Context, in *model.LogActionRelatedListInput) (out *model.LogActionRelatedListOutput, err error)
		Record(ctx context.Context, in *model.LogActionInput) error
		Success(ctx context.Context, actionId, objId string, descAndRelatedIdExt ...any) error
		Fail(ctx context.Context, actionId, objId string, descAndRelatedIdExt ...any) error
	}
	ILogError interface {
		List(ctx context.Context, in *do.LogErrorListInput) (out *do.LogErrorListOutput, err error)
		Add(ctx context.Context, in *do.LogError) (lastInsertId int64, err error)
		Error(ctx context.Context, msg string, errType uint)
	}
	IOptLog interface {
		// Get 读取SKU
		Get(ctx context.Context, id any) (out *entity.OptLog, err error)
		// Gets 读取多条SKU
		Gets(ctx context.Context, id any) (list []*entity.OptLog, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.OptLogListInput) (out []*entity.OptLog, err error)
		// List 分页读取
		List(ctx context.Context, in *model.OptLogListInput) (out *model.OptLogListOutput, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.OptLog) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// OptLogAssocAuditToCert 关联审核记录到证书记录
		OptLogAssocAuditToCert(ctx context.Context, buyerStoreId uint) error
	}
)

var (
	localLogAction ILogAction
	localLogError  ILogError
	localOptLog    IOptLog
)

func LogAction() ILogAction {
	if localLogAction == nil {
		panic("implement not found for interface ILogAction, forgot register?")
	}
	return localLogAction
}

func RegisterLogAction(i ILogAction) {
	localLogAction = i
}

func LogError() ILogError {
	if localLogError == nil {
		panic("implement not found for interface ILogError, forgot register?")
	}
	return localLogError
}

func RegisterLogError(i ILogError) {
	localLogError = i
}

func OptLog() IOptLog {
	if localOptLog == nil {
		panic("implement not found for interface IOptLog, forgot register?")
	}
	return localOptLog
}

func RegisterOptLog(i IOptLog) {
	localOptLog = i
}
