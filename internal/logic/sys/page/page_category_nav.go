package page

import (
	"context"

	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sPageCategoryNav struct{}

func init() {
	service.RegisterPageCategoryNav(NewPageCategoryNav())
}

func NewPageCategoryNav() *sPageCategoryNav {
	return &sPageCategoryNav{}
}

// Find 查询数据
func (s *sPageCategoryNav) Find(ctx context.Context, in *do.PageCategoryNavListInput) (out []*entity.PageCategoryNav, err error) {
	out, err = dao.PageCategoryNav.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sPageCategoryNav) List(ctx context.Context, in *do.PageCategoryNavListInput) (out *do.PageCategoryNavListOutput, err error) {
	out, err = dao.PageCategoryNav.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sPageCategoryNav) Add(ctx context.Context, in *do.PageCategoryNav) (lastInsertId int64, err error) {
	lastInsertId, err = dao.PageCategoryNav.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sPageCategoryNav) Edit(ctx context.Context, in *do.PageCategoryNav) (affected int64, err error) {
	_, err = dao.PageCategoryNav.Edit(ctx, in.CategoryNavId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sPageCategoryNav) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.PageCategoryNav.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// PcLayout PC头尾数据
func (s *sPageCategoryNav) GetPcLayout(ctx context.Context) (resultSlice []interface{}, err error) {
	// 读取页面分类导航
	pageCategoryNavs, err := dao.PageCategoryNav.Find(ctx, &do.PageCategoryNavListInput{
		Where: do.PageCategoryNav{CategoryNavEnable: true},
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_ASC,
			Sidx: dao.PageCategoryNav.Columns().CategoryNavOrder,
		},
	})
	if err != nil {
		return nil, err
	}

	// 无用数据较多，可以独立封装一个数据，只传必须数据
	productCategoryListReq := &do.ProductCategoryListInput{
		Where: do.ProductCategory{
			CategoryIsEnable: true,
		},
	}
	// 获取树状分类
	categoryRes, err := service.ProductCategory().GetTree(ctx, productCategoryListReq, 0)
	if err != nil {
		return nil, err
	}

	// 读取所有商品信息
	itemIds := make([]uint64, 0)
	for _, item := range pageCategoryNavs {
		// 处理商品信息
		if item.CategoryNavType == 2 {
			itemIds = append(itemIds, gconv.SliceUint64(item.ItemIds)...)
		}
	}

	var items []*entity.ProductItem
	if len(itemIds) > 0 {
		items, err = dao.ProductItem.Gets(ctx, itemIds)
		if err != nil {
			return nil, err
		}
	}

	for i := range pageCategoryNavs {
		item := pageCategoryNavs[i]
		input := &model.PageCategoryNavVo{}
		gconv.Scan(item, input)

		// 处理分类编号
		if input.CategoryNavType == 1 {
			categoryId := gconv.Uint(input.CategoryIds)
			if categoryId != 0 {
				for _, category := range categoryRes {
					if category.CategoryId == categoryId {
						input.ProductCategoryTree = category
						break
					}
				}
			}
		}

		// 处理商品信息
		if input.CategoryNavType == 2 {
			var productItemVoList []*entity.ProductItem
			itemIdList := gconv.SliceUint64(gstr.Split(input.ItemIds, ","))
			for _, itemId := range itemIdList {
				for _, productItem := range items {
					if productItem.ItemId == itemId {
						productItemVoList = append(productItemVoList, productItem)
						break
					}
				}
			}
			input.ProductItems = productItemVoList
		}
		resultSlice = append(resultSlice, input)
	}

	return resultSlice, nil
}
