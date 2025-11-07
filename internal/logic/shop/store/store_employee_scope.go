package store

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreEmployeeScope struct{}

func init() {
	service.RegisterStoreEmployeeScope(NewStoreEmployeeScope())
}

func NewStoreEmployeeScope() *sStoreEmployeeScope {
	return &sStoreEmployeeScope{}
}

func (s sStoreEmployeeScope) Save(ctx context.Context, in *model.AddEmployeeScopeInput) error {
	errTx := dao.StoreEmployeeScope.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧的记录
		_, err := dao.StoreEmployeeScope.RemoveWhere(ctx, &do.StoreEmployeeScopeListInput{
			Where: do.StoreEmployeeScope{
				StoreId: in.StoreId,
				UserId:  in.UserId,
			},
		})
		if err != nil {
			return err
		}
		g.Log().Info(ctx, &in)
		data := make([]*do.StoreEmployeeScope, 0, len(in.BuyerStoreIds))
		for _, v := range in.BuyerStoreIds {
			data = append(data, &do.StoreEmployeeScope{
				StoreId:  in.StoreId,
				UserId:   in.UserId,
				ScopeObj: "customer",
				ScopeVal: v,
			})
		}
		// 批量插入
		_, err = dao.StoreEmployeeScope.Saves(ctx, data)
		if err != nil {
			return err
		}

		return nil
	})
	return errTx
}

func (s sStoreEmployeeScope) Get(ctx context.Context, userId, storeId uint) (*model.EmployeeScope, error) {
	scope := &model.EmployeeScope{
		BuyerStoreIds: make([]int64, 0, 10),
	}
	// 查询员工授权范围
	list := make([]*entity.StoreEmployeeScope, 0, 10)
	err := dao.StoreEmployeeScope.Ctx(ctx).As("s").
		InnerJoin(dao.StoreCustomer.Table(), "c", "s.scope_val=c.buyer_store_id and s.store_id=c.store_id").
		Where("s."+dao.StoreEmployeeScope.Columns().StoreId, storeId).
		Where("s."+dao.StoreEmployeeScope.Columns().UserId, userId).
		Fields("s.scope_obj, s.scope_val").
		Scan(&list)

	if err != nil {
		return nil, err
	}
	for _, v := range list {
		if v.ScopeObj == "customer" {
			scope.BuyerStoreIds = append(scope.BuyerStoreIds, v.ScopeVal)
		}
	}
	return scope, nil
}
