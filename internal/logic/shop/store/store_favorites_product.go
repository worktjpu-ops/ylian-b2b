package store

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sStoreFavoritesProduct struct{}

func init() {
	service.RegisterStoreFavoritesProduct(NewStoreFavoritesProduct())
}

func NewStoreFavoritesProduct() *sStoreFavoritesProduct {
	return &sStoreFavoritesProduct{}
}

// Add 新增商品SPU收藏
func (s *sStoreFavoritesProduct) Add(ctx context.Context, in *model.StoreFavoritesProductAddInput) (err error) {
	if len(in.ProductList) == 0 {
		return gerror.New("新增收藏商品SPU的数据不能为空")
	}
	productIds := make([]interface{}, 0, len(in.ProductList))
	for i := range in.ProductList {
		productIds = append(productIds, in.ProductList[i].ProductId)
	}
	productExists, errGet := dao.ProductIndex.Find(ctx, &do.ProductIndexListInput{
		Where: do.ProductIndex{ProductId: productIds},
	})
	if errGet != nil {
		return errGet
	}

	if len(productExists) != len(in.ProductList) {
		return gerror.New("收藏的商品SPU不存在")
	}

	err = dao.StoreFavoritesProduct.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		_, errSave := dao.StoreFavoritesProduct.Saves(ctx, in.ProductList)

		if errSave != nil {
			return errSave
		}

		return nil
	})

	return
}

// Remove 删除商品SPU收藏
func (s *sStoreFavoritesProduct) Remove(ctx context.Context, storeId, productId any) (err error) {
	err = dao.StoreFavoritesProduct.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errRemove := dao.StoreFavoritesProduct.Remove(ctx, storeId, productId)

		if errRemove != nil {
			return errRemove
		}
		return nil
	})

	return err
}

// List 商品SPU收藏列表
func (s *sStoreFavoritesProduct) List(ctx context.Context, in *model.StoreFavoritesProductListInput) (out *model.StoreFavoritesProductListOutput, err error) {
	productList, errDao := dao.StoreFavoritesProduct.Find(ctx, in)
	if errDao != nil {
		return nil, errDao
	}
	out = &model.StoreFavoritesProductListOutput{
		ProductList: make([]*model.StoreFavoritesProductVo, 0),
	}
	if len(productList) == 0 {
		return out, nil
	}

	//for _, item := range productList {
	//	out.ProductList = append(out.ProductList, &model.StoreFavoritesProductVo{
	//	})
	//}

	if errScan := gconv.Scan(productList, &out.ProductList); errScan != nil {
		return nil, errScan
	}

	return out, err
}
