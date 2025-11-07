package optlog

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type OptLog struct {
	ctx     context.Context
	in      *do.OptLog
	handler HandlerOptLog
}

type HandlerOptLog func() []*model.OptMsg

func InitOptLogFromCtx(ctx context.Context, obj model.OptObjEnum) *OptLog {
	return &OptLog{
		in: &do.OptLog{
			OptObj:       obj,
			OptStoreId:   service.BizCtx().GetStoreId(ctx),
			OptStoreType: service.BizCtx().GetStoreTpe(ctx),
			OptUserId:    service.BizCtx().GetUserId(ctx),
		},
		ctx: ctx,
	}
}

func (t *OptLog) WithObjStoreId(storeId uint) *OptLog {
	t.in.ObjStoreId = storeId
	return t
}

func (t *OptLog) WithObj(h HandlerOptLog) *OptLog {
	t.handler = h
	return t
}

func (t *OptLog) doHandler() error {
	t.in.OptMsg = t.handler()
	return nil
}

func (t *OptLog) Success() error {
	t.in.OptResult = 0

	if err := t.doHandler(); err != nil {
		return err
	}

	_, errSave := dao.OptLog.Save(t.ctx, t.in)
	return errSave
}
func (t *OptLog) Fail(e error) error {
	t.in.OptResult = 1
	t.in.OptErrMsg = e.Error()

	if err := t.doHandler(); err != nil {
		return err
	}

	_, errSave := dao.OptLog.Save(t.ctx, t.in)
	return errSave
}
