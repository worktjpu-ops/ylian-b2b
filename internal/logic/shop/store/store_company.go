package store

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sStoreCompany struct{}

func init() {
	service.RegisterStoreCompany(NewStoreCompany())
}

func NewStoreCompany() *sStoreCompany {
	return &sStoreCompany{}
}

// Get 查询一条记录
func (s *sStoreCompany) Get(ctx context.Context, id any) (out *entity.StoreCompany, err error) {
	var entities []*entity.StoreCompany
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
func (s *sStoreCompany) Gets(ctx context.Context, id any) (list []*entity.StoreCompany, err error) {
	list, err = dao.StoreCompany.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreCompany) Find(ctx context.Context, in *do.StoreCompanyListInput) (out []*entity.StoreCompany, err error) {
	out, err = dao.StoreCompany.Find(ctx, in)
	if err != nil {
		return nil, err
	}

	return out, err
}

// List 分页读取
func (s *sStoreCompany) List(ctx context.Context, in *do.StoreCompanyListInput) (out *do.StoreCompanyListOutput, err error) {
	out, err = dao.StoreCompany.List(ctx, in)
	if err != nil {
		return nil, err
	}

	return out, err
}

// Add 新增
func (s *sStoreCompany) Add(ctx context.Context, in *do.StoreCompany) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreCompany.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreCompany) Edit(ctx context.Context, in *do.StoreCompany) (affected int64, err error) {
	_, err = dao.StoreCompany.Edit(ctx, in.CompanyAssocId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreCompany) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.StoreCompany.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetIdsBelongToStore 获取该店铺管理的所有店铺ID
func (s *sStoreCompany) GetIdsBelongToStore(ctx context.Context, storeId uint, storeGroupId int64) []uint {
	out := make([]uint, 0, 10)
	out = append(out, storeId)

	// todo 暂不考虑多级组织架构
	res, err := s.Find(ctx, &do.StoreCompanyListInput{
		Where: do.StoreCompany{
			CompanyStoreId: storeId,
			StoreGroupId:   storeGroupId,
		},
	})
	if err != nil {
		return out
	}
	for i := range res {
		out = append(out, res[i].StoreId)
	}

	return out
}

// CheckBelongToMeFromCtx 判断店铺是否属于我
func (s *sStoreCompany) CheckBelongToMeFromCtx(ctx context.Context, storeId uint) error {
	ids := s.GetIdsBelongToStore(ctx, service.BizCtx().GetStoreId(ctx), 0)
	for i := range ids {
		if ids[i] == storeId {
			return nil
		}
	}

	return gerror.NewCode(code.AuthNoDataWPerm)
}

// GetStoreBelongToWhichCompany 返回店铺所属的集团ID（公司）
func (s *sStoreCompany) GetStoreBelongToWhichCompany(ctx context.Context, storeId uint) (companyId uint, err error) {

	storeCompany, err := dao.StoreCompany.FindOne(ctx, &do.StoreCompanyListInput{Where: do.StoreCompany{StoreId: storeId}})

	if err != nil {
		return 0, err
	}

	if storeCompany == nil {
		return 0, nil
	}

	return storeCompany.CompanyStoreId, nil
}
