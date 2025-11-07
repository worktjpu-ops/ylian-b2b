package product

import (
	"context"
	"fmt"
	"strings"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sProductSpec struct{}

func init() {
	service.RegisterProductSpec(NewProductSpec())
}

func NewProductSpec() *sProductSpec {
	return &sProductSpec{}
}

// Get 读取规格
func (s *sProductSpec) Get(ctx context.Context, id any) (out *entity.ProductSpec, err error) {
	var list []*entity.ProductSpec
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条规格
func (s *sProductSpec) Gets(ctx context.Context, id any) (list []*entity.ProductSpec, err error) {
	err = dao.ProductSpec.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductSpec) Find(ctx context.Context, in *do.ProductSpecListInput) (out []*entity.ProductSpec, err error) {
	out, err = dao.ProductSpec.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductSpec) List(ctx context.Context, in *do.ProductSpecListInput) (out *do.ProductSpecListOutput, err error) {
	in.Sort = ml.ORDER_BY_ASC
	in.Sidx = dao.ProductSpec.Columns().SpecId
	out, err = dao.ProductSpec.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductSpec) Add(ctx context.Context, in *do.ProductSpec) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductSpec.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductSpec) Edit(ctx context.Context, in *do.ProductSpec) (affected int64, err error) {
	_, err = dao.ProductSpec.Edit(ctx, in.SpecId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductSpec) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.ProductSpec.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sProductSpec) GetListForSeller(ctx context.Context, in *model.SellerPtSpecInput) (*model.SellerPtSpecOutput, error) {

	return nil, nil
}

func (s *sProductSpec) GetSpuSpecMap(ctx context.Context, productIds []uint64) (map[uint64][]*model.ISpecVo, error) {
	out := make(map[uint64][]*model.ISpecVo)

	type tmpSpecVo struct {
		ProductId uint64 `json:"product_id"` // 产品编号

		SpecId   int64  `json:"spec_id"          ` // 规格编号
		SpecName string `json:"spec_name"    `     // 规格名称

		SpecItemId   int64  `json:"spec_item_id"     ` // 规格值编号
		SpecItemName string `json:"spec_item_name"   ` // 规格值名称
	}
	specList := make([]*tmpSpecVo, 0)
	err := dao.ProductSpec.Ctx(ctx).As("ps").
		InnerJoin(dao.ProductSpecItem.Table(), "psi", "ps.spec_id = psi.spec_id").
		Fields("ps.*,psi.spec_item_id,psi.spec_item_name").
		OrderAsc("psi.spec_id").OrderAsc("psi.spec_item_id").
		WhereIn("ps.product_id", productIds).Scan(&specList)

	if err != nil {
		return nil, err
	}
	for _, item := range specList {
		pid := item.ProductId
		if _, ok := out[pid]; !ok {
			out[pid] = make([]*model.ISpecVo, 0)
		}
		out[pid] = append(out[pid], &model.ISpecVo{
			Id:   item.SpecId,
			Name: item.SpecName,
			Item: model.ISpecItemVo{
				Id:   item.SpecItemId,
				Name: item.SpecItemName,
			},
		})
	}
	return out, nil
}
func (s *sProductSpec) GetSkuSpecMap(ctx context.Context, itemIds []uint64) (map[uint64][]*model.ISpecVo, error) {
	out := make(map[uint64][]*model.ISpecVo)

	type tmpSpecVo struct {
		ItemId uint64 `json:"item_id"` // 产品编号

		SpecId   int64  `json:"spec_id"          ` // 规格编号
		SpecName string `json:"spec_name"    `     // 规格名称

		SpecItemId   int64  `json:"spec_item_id"     ` // 规格值编号
		SpecItemName string `json:"spec_item_name"   ` // 规格值名称
	}
	specList := make([]*tmpSpecVo, 0)
	err := dao.ProductSpec.Ctx(ctx).As("ps").
		InnerJoin(dao.ProductSpecItem.Table(), "psi", "ps.spec_id = psi.spec_id").
		Fields("ps.spec_name,psi.*").
		OrderAsc("psi.spec_id").OrderAsc("psi.spec_item_id").
		WhereIn("psi.item_id", itemIds).Scan(&specList)

	if err != nil {
		return nil, err
	}
	for _, item := range specList {
		id := item.ItemId
		if _, ok := out[id]; !ok {
			out[id] = make([]*model.ISpecVo, 0)
		}
		out[id] = append(out[id], &model.ISpecVo{
			Id:   item.SpecId,
			Name: item.SpecName,
			Item: model.ISpecItemVo{
				Id:   item.SpecItemId,
				Name: item.SpecItemName,
			},
		})
	}
	return out, nil
}

func (s *sProductSpec) GetSkuSpecString(in []*model.ISpecVo) string {
	var names []string
	for _, vo := range in {
		names = append(names, fmt.Sprintf("%s:%s", vo.Name, vo.Item.Name))
	}
	return strings.Join(names, "|")
}
