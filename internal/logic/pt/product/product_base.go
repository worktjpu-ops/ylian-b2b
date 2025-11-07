package product

import (
	"context"
	"fmt"
	"sort"

	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
)

type sProductBase struct{}

func init() {
	service.RegisterProductBase(NewProductBase())
}

func NewProductBase() *sProductBase {
	return &sProductBase{}
}

// Find 查询数据
func (s *sProductBase) Find(ctx context.Context, in *do.ProductBaseListInput) (out []*entity.ProductBase, err error) {
	out, err = dao.ProductBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductBase) List(ctx context.Context, in *do.ProductBaseListInput) (out *do.ProductBaseListOutput, err error) {
	out, err = dao.ProductBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductBase) Add(ctx context.Context, in *do.ProductBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductBase) Edit(ctx context.Context, in *do.ProductBase) (affected int64, err error) {
	_, err = dao.ProductBase.Edit(ctx, in.ProductId, in)
	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sProductBase) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.ProductBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetAttr 获取属性
func (s *sProductBase) GetAttr(ctx context.Context, id any) (out *model.ProductAttrOutput, err error) {
	out = &model.ProductAttrOutput{
		Assists: make([]*model.AssistVo, 0),
		Brands:  make([]*entity.ProductBrand, 0),
		Specs:   make([]*model.SpecVo, 0),
	}

	if err := s.injectAssistAttr(ctx, id, out); err != nil {
		return nil, err
	}
	if err := s.injectBrandAttr(ctx, id, out); err != nil {
		return nil, err
	}
	if err := s.injectSpecAttr(ctx, id, out); err != nil {
		return nil, err
	}
	return out, nil
}

// injectBrandAttr 注入属性
func (s *sProductBase) injectBrandAttr(ctx context.Context, id any, out *model.ProductAttrOutput) error {
	brands, errProductBrand := service.ProductBrand().Find(ctx, &do.ProductBrandListInput{
		Where: do.ProductBrand{CategoryId: id},
	})
	if errProductBrand != nil {
		return errProductBrand
	}
	if len(brands) > 0 {
		out.Brands = brands
	}
	return nil
}

// injectAssistAttr 注入属性
func (s *sProductBase) injectAssistAttr(ctx context.Context, id any, out *model.ProductAttrOutput) error {
	//读取属性
	assists, errProductAssist := service.ProductAssist().Find(ctx, &do.ProductAssistListInput{
		Where: do.ProductAssist{CategoryId: id},
	})
	if errProductAssist != nil {
		return errProductAssist
	}
	if len(assists) == 0 {
		return nil
	}
	if errScan := gconv.Scan(assists, &out.Assists); errScan != nil {
		return errScan
	}

	//读取属性值
	// 创建一个空 map 用于存储属性值
	assistIds := array.Column(assists, dao.ProductAssist.Columns().AssistId)
	assistMap := make(map[interface{}][]*entity.ProductAssistItem)
	assistItems, errProductAssistItem := service.ProductAssistItem().Find(ctx, &do.ProductAssistItemListInput{
		Where: do.ProductAssistItem{AssistId: assistIds},
	})
	if errProductAssistItem != nil {
		return errProductAssistItem
	}

	for i := range assistItems {
		assistMap[assistItems[i].AssistId] = append(assistMap[assistItems[i].AssistId], assistItems[i])
	}

	for i := range out.Assists {
		out.Assists[i].Items = assistMap[out.Assists[i].AssistId]
	}
	return nil
}

// injectSpecAttr 注入属性
func (s *sProductBase) injectSpecAttr(ctx context.Context, id any, out *model.ProductAttrOutput) error {
	specs, err := service.ProductSpec().Find(ctx, &do.ProductSpecListInput{})
	if err != nil {
		return err
	}
	if len(specs) == 0 {
		return nil
	}
	if errScan := gconv.Scan(specs, &out.Specs); errScan != nil {
		return errScan
	}

	// 创建一个空 map 用于存储规格值
	specIds := array.Column(specs, dao.ProductSpec.Columns().SpecId)
	specMap := make(map[interface{}][]*entity.ProductSpecItem)
	specItems, errProductSpecItem := service.ProductSpecItem().Find(ctx, &do.ProductSpecItemListInput{
		Where: do.ProductSpecItem{SpecId: specIds},
	})
	if errProductSpecItem != nil {
		return errProductSpecItem
	}

	for i := range specItems {
		specMap[specItems[i].SpecId] = append(specMap[specItems[i].SpecId], specItems[i])
	}
	for i := range out.Specs {
		out.Specs[i].Items = specMap[out.Specs[i].SpecId]
	}
	return nil
}

// GetPtUniqId 获取商品属性索引
func (s *sProductBase) GetPtUniqId(ctx context.Context, productId any) (map[string]*model.PtUniqId, error) {
	out := make(map[string]*model.PtUniqId, 10)
	items, err := service.ProductItem().Find(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ProductId:  productId,
			ItemEnable: consts.ProductStateNormal,
		},
	})
	if err != nil {
		return nil, err
	}
	for i := range items {
		id := model.PtUniqId{}
		if err := gconv.Scan(items[i], &id); err != nil {
			return nil, err
		}
		spec := make([]*model.ISpecVo, 0)
		if err := gconv.Scan(items[i].ItemSpec, &spec); err != nil {
			return nil, err
		}
		if len(spec) > 0 {
			specItemId := make([]int64, 0)
			for k := range spec {
				specItemId = append(specItemId, spec[k].Item.Id)
			}
			sort.Slice(specItemId, func(i, j int) bool {
				return specItemId[i] < specItemId[j]
			})
			id.SpecItemKey = gstr.JoinAny(specItemId, "_")
			key := fmt.Sprintf("spec_%s", id.SpecItemKey)
			out[key] = &id
		}
	}

	return out, nil
}
