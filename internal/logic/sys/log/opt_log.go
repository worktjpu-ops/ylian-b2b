package log

import (
	"context"

	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sOptLog struct{}

func init() {
	service.RegisterOptLog(NewOptLog())
}

func NewOptLog() *sOptLog {
	return &sOptLog{}
}

// Get 读取规格
func (s *sOptLog) Get(ctx context.Context, id any) (out *entity.OptLog, err error) {
	return dao.OptLog.Get(ctx, id)
}

// Gets 读取多条规格
func (s *sOptLog) Gets(ctx context.Context, id any) (list []*entity.OptLog, err error) {
	err = dao.OptLog.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOptLog) Find(ctx context.Context, in *model.OptLogListInput) (out []*entity.OptLog, err error) {
	return dao.OptLog.Find(ctx, &in.BaseList, in.Where)
}

// List 分页读取
func (s *sOptLog) List(ctx context.Context, in *model.OptLogListInput) (out *model.OptLogListOutput, err error) {
	return dao.OptLog.List(ctx, &in.BaseList, in.Where)
}

// Add 新增
func (s *sOptLog) Add(ctx context.Context, in *do.OptLog) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OptLog.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOptLog) Edit(ctx context.Context, in *do.OptLog) (affected int64, err error) {
	_, err = dao.OptLog.Edit(ctx, in.Id, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOptLog) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.OptLog.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// OptLogAssocAuditToCert 关联审核记录到证书记录
func (s *sOptLog) OptLogAssocAuditToCert(ctx context.Context, objStoreId uint) error {
	q2 := &model.OptLogListInput{}
	q2.Order = append(q2.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.OptLog.Columns().CreatedAt,
	})
	q2.Size = 1
	res, err := dao.OptLog.FindOne(ctx, &q2.BaseList, do.OptLog{
		ObjStoreId: objStoreId,
		OptObj:     []model.OptObjEnum{consts.OptObjAdminAudit},
	})
	if err != nil {
		return err
	}
	if res == nil {
		return nil
	}

	q := &model.OptLogListInput{
		Where: do.OptLog{
			ObjStoreId: objStoreId,
			OptObj: []model.OptObjEnum{
				consts.OptObjBuyerCert,
				consts.OptObjBuyerCreate,
				consts.OptObjSellerAddEntry,
				consts.OptObjSellerEditEntry,
			},
		},
	}
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.OptLog.Columns().CreatedAt,
	})
	q.Size = 1
	res2, err2 := dao.OptLog.FindOne(ctx, &q.BaseList, q.Where)
	if err2 != nil {
		return err2
	}
	if res2 == nil {
		return nil
	}

	_, errEdit := dao.OptLog.Edit(ctx, res2.Id, &do.OptLog{
		AssocObj: consts.OptObjAdminAudit,
		AssocId:  res.Id,
	})
	if errEdit != nil {
		return errEdit
	}

	return nil
}
