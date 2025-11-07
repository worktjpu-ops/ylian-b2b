package store

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sStoreCartTplItem struct{}

func init() {
	service.RegisterStoreCartTplItem(NewStoreCartTplItem())
}

func NewStoreCartTplItem() *sStoreCartTplItem {
	return &sStoreCartTplItem{}
}

// Add 新增模板
func (s *sStoreCartTplItem) Add(ctx context.Context, in []*do.StoreCartTplItem) (err error) {
	tpl, errTplFind := dao.StoreCartTpl.Find(ctx, &model.StoreCartTplListInput{
		Where: do.StoreCartTpl{
			BuyerStoreId: service.BizCtx().GetStoreId(ctx),
			TplId:        in[0].TplId,
		},
	})
	if errTplFind != nil {
		g.Log().Error(ctx, errTplFind, tpl)
		return gerror.New("查询失败")
	}
	if len(tpl) == 0 {
		return gerror.New("模板不存在")
	}

	ids := make([]interface{}, 0, len(in))
	for _, v := range in {
		ids = append(ids, v.ItemId)
	}

	req := model.StoreCartTplItemListInput{
		Where: do.StoreCartTplItem{
			BuyerStoreId: service.BizCtx().GetStoreId(ctx),
			TplId:        in[0].TplId,
		},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreCartTplItem.Columns().ItemId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := service.StoreCartTplItem().Find(ctx, &req)
	if errFind != nil {
		g.Log().Error(ctx, errFind, ret)
		return gerror.New("查询失败")
	}
	mp := make(map[interface{}]interface{}, len(ret))
	if len(ret) > 0 {
		for i := range ret {
			mp[ret[i].ItemId] = ret[i].TplItemId
		}
	}

	err = dao.StoreCartTplItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, v := range in {
			// 同一模板的同一个产品只能存在一个，数量累加
			if tplItemId, ok := mp[v.ItemId]; ok {
				_, errIncrement := dao.StoreCartTplItem.Increment(ctx, tplItemId, dao.StoreCartTplItem.Columns().CartQuantity, v.CartQuantity)

				if errIncrement != nil {
					return errIncrement
				}
			} else {
				_, errSave := dao.StoreCartTplItem.Add(ctx, v)
				if errSave != nil {
					return errSave
				}
			}
		}
		return nil
	})

	return
}

// Edit 新增模板
func (s *sStoreCartTplItem) Edit(ctx context.Context, in []*do.StoreCartTplItem) (err error) {
	tpl, errTplFind := dao.StoreCartTpl.Find(ctx, &model.StoreCartTplListInput{
		Where: do.StoreCartTpl{
			BuyerStoreId: service.BizCtx().GetStoreId(ctx),
			TplId:        in[0].TplId,
		},
	})
	if errTplFind != nil {
		g.Log().Error(ctx, errTplFind, tpl)
		return gerror.New("查询失败")
	}
	if len(tpl) == 0 {
		return gerror.New("模板不存在")
	}

	ids := make([]interface{}, 0, len(in))
	for _, v := range in {
		ids = append(ids, v.TplItemId)
	}

	req := model.StoreCartTplItemListInput{
		Where: do.StoreCartTplItem{
			BuyerStoreId: service.BizCtx().GetStoreId(ctx),
			TplId:        in[0].TplId,
		},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreCartTplItem.Columns().TplItemId,
					Val:    ids,
					Symbol: ml.NOT_IN,
				},
			},
		},
	}
	delItems, errFind := service.StoreCartTplItem().Find(ctx, &req)
	if errFind != nil {
		g.Log().Error(ctx, errFind, delItems)
		return gerror.New("查询失败")
	}

	err = dao.StoreCartTplItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if len(delItems) > 0 {
			delIds := make([]interface{}, 0, len(delItems))
			_, errRemove := dao.StoreCartTplItem.Remove(ctx, delIds)

			if errRemove != nil {
				return errRemove
			}
		}

		_, errSave := dao.StoreCartTplItem.Saves(ctx, in)

		if errSave != nil {
			return errSave
		}
		return nil
	})
	return
}

// Remove 删除模板
func (s *sStoreCartTplItem) Remove(ctx context.Context, id any) (err error) {
	err = dao.StoreCartTplItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errRemove := dao.StoreCartTplItem.Remove(ctx, id)

		if errRemove != nil {
			return errRemove
		}
		return nil
	})

	return err
}

// List 模板列表
func (s *sStoreCartTplItem) List(ctx context.Context, in *model.StoreCartTplItemListInput) (out *model.StoreCartTplItemListOutput, err error) {
	// 模板列表
	out, err = dao.StoreCartTplItem.List(ctx, in)
	if err != nil {
		return nil, err
	}
	// 获取商品信息
	itemIds := make([]int64, 0, len(out.Items))
	for _, item := range out.Items {
		itemIds = append(itemIds, item.ItemId)
	}
	productItem, errSrv := service.ProductItem().Gets(ctx, itemIds)
	if errSrv != nil {
		return nil, errSrv
	}

	categoryIds := make([]uint, 0, len(productItem))
	productItemMap := make(map[int64]*entity.ProductItem, len(productItem))
	for _, item := range productItem {
		productItemMap[int64(item.ItemId)] = item
		categoryIds = append(categoryIds, item.CategoryId)
	}
	category, errCategory := service.ProductCategory().Gets(ctx, categoryIds)
	if errCategory != nil {
		return nil, errCategory
	}
	categoryMap := make(map[uint]*entity.ProductCategory, len(category))
	for _, item := range category {
		categoryMap[item.CategoryId] = item
	}

	for i, cartItem := range out.Items {
		out.Items[i].ItemName = productItemMap[cartItem.ItemId].ItemName
		out.Items[i].CategoryId = productItemMap[cartItem.ItemId].CategoryId
		out.Items[i].CategoryName = categoryMap[out.Items[i].CategoryId].CategoryName
		out.Items[i].ItemSalePrice = productItemMap[cartItem.ItemId].ItemSalePrice
		out.Items[i].AvailableQuantity = productItemMap[cartItem.ItemId].AvailableQuantity
	}
	return
}

// Find 查询数据
func (s *sStoreCartTplItem) Find(ctx context.Context, in *model.StoreCartTplItemListInput) (out []*entity.StoreCartTplItem, err error) {
	out, err = dao.StoreCartTplItem.Find(ctx, in)
	return
}

// Get 查询数据
func (s *sStoreCartTplItem) Get(ctx context.Context, id any) (out *entity.StoreCartTplItem, err error) {
	return dao.StoreCartTplItem.Get(ctx, id)
}
