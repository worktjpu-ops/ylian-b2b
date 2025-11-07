package product

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sProductSpecItem struct{}

func init() {
	service.RegisterProductSpecItem(NewProductSpecItem())
}

func NewProductSpecItem() *sProductSpecItem {
	return &sProductSpecItem{}
}

// 读取类型
func (s *sProductSpecItem) Get(ctx context.Context, id any) (out *entity.ProductSpecItem, err error) {
	var list []*entity.ProductSpecItem
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// 读取多条类型
func (s *sProductSpecItem) Gets(ctx context.Context, id any) (list []*entity.ProductSpecItem, err error) {
	err = dao.ProductSpecItem.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductSpecItem) Find(ctx context.Context, in *do.ProductSpecItemListInput) (out []*entity.ProductSpecItem, err error) {
	out, err = dao.ProductSpecItem.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductSpecItem) List(ctx context.Context, in *do.ProductSpecItemListInput) (out *do.ProductSpecItemListOutput, err error) {

	out, err = dao.ProductSpecItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductSpecItem) Add(ctx context.Context, in *do.ProductSpecItem) (int64, error) {
	lastInsertId, err := dao.ProductSpecItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductSpecItem) Edit(ctx context.Context, in *do.ProductSpecItem) (int64, error) {
	effected, err := dao.ProductSpecItem.Edit(ctx, in.SpecItemId, in)

	if err != nil {
		return 0, err
	}
	return effected, nil
}

// Remove 删除多条记录模式
func (s *sProductSpecItem) Remove(ctx context.Context, id any, storeId uint) (affected int64, err error) {
	q := &do.ProductItemListInput{}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.ProductItem.Columns().SpecItemIds,
		Val:    gstr.JoinAny(id, ","),
		Symbol: ml.FIND_IN_SET_STR,
	})
	num, err := dao.ProductItem.Count(ctx, q)
	if err != nil {
		return 0, err
	}
	if num > 0 {
		return 0, gerror.NewCode(code.ProductSpecRemoveFail, "规格已被使用，不能删除")
	}
	affected, err = dao.ProductSpecItem.RemoveWhere(ctx, &do.ProductSpecItemListInput{
		Where: do.ProductSpecItem{
			SpecItemId: id,
			StoreId:    storeId,
		},
	})

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetListForSeller 规格列表
func (s *sProductSpecItem) buildQuery(ctx context.Context, in *model.SellerPtSpecItemInput) *do.ProductSpecItemListInput {
	query := &do.ProductSpecItemListInput{
		BaseList: in.BaseList,
	}
	query.Sidx = ""

	query.BaseList.Order = append(query.BaseList.Order, &ml.BaseOrder{
		Sort: query.Sort,
		Sidx: dao.ProductSpecItem.Columns().SpecItemId,
	})
	if in.StoreId != 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductSpecItem.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}

	if len(in.SpecId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductSpecItem.Columns().SpecId,
			Val:    in.SpecId,
			Symbol: ml.IN,
		})
	}
	if in.SpecItemId > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductSpecItem.Columns().SpecItemId,
			Val:    in.SpecItemId,
			Symbol: ml.IN,
		})
	}
	if len(in.Search) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductSpecItem.Columns().SpecItemName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	return query
}

// GetListForSeller 规格列表
func (s *sProductSpecItem) GetListForSeller(ctx context.Context, in *model.SellerPtSpecItemInput) (*model.SellerPtSpecItemOutput, error) {
	query := s.buildQuery(ctx, in)
	list, err := s.List(ctx, query)
	if err != nil {
		return nil, err
	}
	out := &model.SellerPtSpecItemOutput{
		Items: make([]*model.SellerPtSpecItemVo, 0),
	}
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	return out, nil
}

// GetSelectListForSeller 规格列表
func (s *sProductSpecItem) GetSelectListForSeller(ctx context.Context, in *model.SellerPtSpecItemInput) ([]*entity.ProductSpecItem, error) {
	in.Sort = ml.ORDER_BY_DESC
	query := s.buildQuery(ctx, in)
	list, err := s.Find(ctx, query)
	if err != nil {
		return nil, err
	}
	out := make([]*entity.ProductSpecItem, 0, 10)
	if err := gconv.Scan(list, &out); err != nil {
		return nil, err
	}

	return out, nil
}
