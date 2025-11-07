package product

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type sProductType struct{}

func init() {
	service.RegisterProductType(NewProductType())
}

func NewProductType() *sProductType {
	return &sProductType{}
}

// 读取类型
func (s *sProductType) Get(ctx context.Context, id any) (out *entity.ProductType, err error) {
	var list []*entity.ProductType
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
func (s *sProductType) Gets(ctx context.Context, id any) (list []*entity.ProductType, err error) {
	err = dao.ProductType.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductType) Find(ctx context.Context, in *do.ProductTypeListInput) (out []*entity.ProductType, err error) {
	out, err = dao.ProductType.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductType) List(ctx context.Context, in *do.ProductTypeListInput) (out *do.ProductTypeListOutput, err error) {
	out, err = dao.ProductType.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductType) Add(ctx context.Context, in *do.ProductType) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductType.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductType) Edit(ctx context.Context, in *do.ProductType) (affected int64, err error) {
	//是否可以取消规格判断

	specIds := in.SpecIds

	//读取当前已经存在的type_id
	typeId := in.TypeId

	//修改
	if !g.IsEmpty(typeId) {
		productTypeOld, err := s.Get(ctx, typeId)

		if err != nil {
			return 0, err
		}

		if productTypeOld != nil {
			specIdsOld := productTypeOld.SpecIds

			typeSpecIdRowOld := gstr.Split(specIdsOld, ",")
			typeSpecIdRow := gstr.Split(specIds.(string), ",")

			for _, typeSpecIdOld := range typeSpecIdRowOld {
				//已经使用,本次更新不存在。
				if !array.InArray(typeSpecIdRow, typeSpecIdOld) {
					input := do.ProductInfoListInput{}

					var findInSetList []uint64

					input.WhereExt = append(input.WhereExt, &ml.WhereExt{
						Column: dao.ProductInfo.Columns().SpecIds,
						Val:    append(findInSetList, gconv.Uint64(typeSpecIdOld)),
						Symbol: ml.FIND_IN_SET,
					})

					count, err := dao.ProductInfo.Count(ctx, &input)

					if err != nil {
						return 0, err
					}

					if count > 0 {
						return 0, gerror.New(fmt.Sprintf("规格 %d 已经被 %d 个SPU商品使用，不可取消关联", typeSpecIdOld, count))
					}
				}
			}
		}
	}

	if g.IsEmpty(specIds) {
		in.SpecIds = ""
	} else {
	}

	if g.IsEmpty(in.BrandIds) {
		in.BrandIds = ""
	}

	_, err = dao.ProductType.Edit(ctx, in.TypeId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Update
func (s *sProductType) UpdateAssistIds(ctx context.Context, typeId interface{}) (affected int64, err error) {
	var in do.ProductAssistListInput
	in.Where.TypeId = typeId

	//特别标记， 一般不允许service 调用 service
	assistIds, err := dao.ProductAssist.FindKey(ctx, &in)

	var productType do.ProductType
	productType.AssistIds = gstr.JoinAny(assistIds, ",")

	_, err = dao.ProductType.Edit(ctx, typeId, &productType)

	if err != nil {
		return 0, err
	}

	return
}

// Remove 删除多条记录模式
func (s *sProductType) Remove(ctx context.Context, id any) (affected int64, err error) {
	//是否内置
	one, err := dao.ProductType.Get(ctx, id)

	if one.TypeBuildin {
		return 0, gerror.New("系统内置，不可删除")
	}

	//是否有子项
	typeCount, err := dao.ProductCategory.Ctx(ctx).Count(do.ProductCategory{TypeId: id})

	if err != nil {
		return 0, err
	}

	if typeCount > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条分类使用，不可删除", typeCount))
	}

	affected, err = dao.ProductType.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
