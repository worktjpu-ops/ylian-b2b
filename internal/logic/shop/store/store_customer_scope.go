package store

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreCustomerScope struct{}

func init() {
	service.RegisterStoreCustomerScope(NewStoreCustomerScope())
}

func NewStoreCustomerScope() *sStoreCustomerScope {
	return &sStoreCustomerScope{}
}

// Get 查询一条记录
func (s *sStoreCustomerScope) Get(ctx context.Context, id any) (out *entity.StoreCustomerScope, err error) {
	var entities []*entity.StoreCustomerScope
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreCustomerScope) Gets(ctx context.Context, id any) (list []*entity.StoreCustomerScope, err error) {
	list, err = dao.StoreCustomerScope.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreCustomerScope) Find(ctx context.Context, in *do.StoreCustomerScopeListInput) (out []*entity.StoreCustomerScope, err error) {
	out, err = dao.StoreCustomerScope.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreCustomerScope) List(ctx context.Context, in *do.StoreCustomerScopeListInput) (out *do.StoreCustomerScopeListOutput, err error) {
	out, err = dao.StoreCustomerScope.List(ctx, in)

	return out, err
}

// Save 新增
func (s *sStoreCustomerScope) Save(ctx context.Context, in *model.AddCustomerVisibleScopeInput) error {
	if len(in.BuyerStoreIds) == 0 {
		return gerror.New("请输入客户编码")
	}
	txErr := dao.StoreCustomerScope.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.StoreCustomerScope.RemoveWhere(ctx, &do.StoreCustomerScopeListInput{
			Where: do.StoreCustomerScope{StoreId: in.StoreId, BuyerStoreId: in.BuyerStoreIds},
		})
		if err != nil {
			return err
		}
		if in.VisibleScope == consts.VisibleScopeGroup {
			if len(in.ScopeVal) == 0 {
				return gerror.New("合作供应商不能为空")
			}
			data := make([]*do.StoreCustomerScope, 0)
			for _, id := range in.BuyerStoreIds {

				for _, v := range in.ScopeVal {
					data = append(data, &do.StoreCustomerScope{
						StoreId:      in.StoreId,
						BuyerStoreId: id,
						ScopeObj:     "store",
						ScopeVal:     v,
					})
				}
			}
			if _, err := dao.StoreCustomerScope.Saves(ctx, data); err != nil {
				return err
			}
		}
		_, err = dao.StoreCustomer.EditWhere(ctx,
			&do.StoreCustomerListInput{Where: do.StoreCustomer{BuyerStoreId: in.BuyerStoreIds}},
			&do.StoreCustomer{VisibleScope: consts.VisibleScopeAll},
		)
		if err != nil {
			return err
		}
		if in.VisibleScope == consts.VisibleScopeSelf || in.VisibleScope == consts.VisibleScopeGroup {
			_, err = dao.StoreCustomer.EditWhere(ctx,
				&do.StoreCustomerListInput{Where: do.StoreCustomer{StoreId: in.StoreId, BuyerStoreId: in.BuyerStoreIds}},
				&do.StoreCustomer{VisibleScope: in.VisibleScope},
			)
			if err != nil {
				return err
			}
		}
		if in.VisibleScope == consts.VisibleScopeGroup {
			_, err = dao.StoreCustomer.EditWhere(ctx,
				&do.StoreCustomerListInput{Where: do.StoreCustomer{StoreId: in.ScopeVal, BuyerStoreId: in.BuyerStoreIds}},
				&do.StoreCustomer{VisibleScope: in.VisibleScope},
			)
			if err != nil {
				return err
			}
		}

		_, err = dao.StoreInfo.EditWhere(ctx,
			&do.StoreInfoListInput{Where: do.StoreInfo{StoreId: in.BuyerStoreIds}},
			&do.StoreInfo{VisibleScope: in.VisibleScope},
		)
		if err != nil {
			return err
		}

		return nil
	})
	return txErr
}

// Remove 删除多条记录模式
func (s *sStoreCustomerScope) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreCustomerScope.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetCustomerVisibleScopeMp 获取客户可见范围
func (s *sStoreCustomerScope) GetCustomerVisibleScopeMp(ctx context.Context, storeId uint, buyerStoreIds []uint) (map[uint][]*model.CustomerVisibleScopeVo, error) {
	res, err := s.Find(ctx, &do.StoreCustomerScopeListInput{Where: do.StoreCustomerScope{StoreId: storeId, BuyerStoreId: buyerStoreIds}})
	if err != nil {
		return nil, err
	}

	ids := make([]uint, 0)
	for _, v := range res {
		ids = append(ids, uint(v.ScopeVal))
	}
	mp, err2 := service.StoreBase().GetStoreBaseVoMap(ctx, ids)
	if err2 != nil {
		return nil, err2
	}
	out := make(map[uint][]*model.CustomerVisibleScopeVo)
	for _, v := range res {
		vo := &model.CustomerVisibleScopeVo{
			StoreCustomerScope: *v,
		}
		if _, ok := mp[uint(v.ScopeVal)]; ok {
			vo.SellerStore = mp[uint(v.ScopeVal)]
		}
		out[v.BuyerStoreId] = append(out[v.BuyerStoreId], vo)
	}
	return out, nil
}

// GetSellerVisibleScopeTypeMp 获取卖家在客户可见范围内的可见类型
func (s *sStoreCustomerScope) GetSellerVisibleScopeTypeMp(ctx context.Context, storeId uint, buyerStoreIds []uint) (map[uint]model.VisibleScopeEnum, error) {
	out := make(map[uint]model.VisibleScopeEnum)

	res, err := s.Find(ctx, &do.StoreCustomerScopeListInput{Where: do.StoreCustomerScope{BuyerStoreId: buyerStoreIds}})
	if err != nil {
		return out, err
	}
	scopeMp := make(map[uint]map[uint]bool)
	for _, v := range res {
		if _, ok := scopeMp[v.BuyerStoreId]; !ok {
			scopeMp[v.BuyerStoreId] = make(map[uint]bool)
		}
		scopeMp[v.BuyerStoreId][uint(v.ScopeVal)] = true
		scopeMp[v.BuyerStoreId][uint(v.ScopeId)] = true
	}

	mpStoreInfo, errStoreInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, buyerStoreIds)
	if errStoreInfo != nil {
		return out, errStoreInfo
	}

	for _, id := range buyerStoreIds {
		if _, ok := mpStoreInfo[id]; !ok {
			continue
		}
		switch mpStoreInfo[id].VisibleScope {
		case consts.VisibleScopeAll:
			out[id] = consts.VisibleScopeAll
		case consts.VisibleScopeSelf:
			if mpStoreInfo[id].CertifierStoreId == storeId {
				out[id] = consts.VisibleScopeSelf
			}
		case consts.VisibleScopeGroup:
			if _, ok := scopeMp[id]; !ok {
				continue
			}
			if _, ok := scopeMp[id][storeId]; ok {
				out[id] = consts.VisibleScopeGroup
			}
		}
	}
	return out, nil
}
