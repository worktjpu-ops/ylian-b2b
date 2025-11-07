package user

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserFavoritesItem struct{}

func init() {
	service.RegisterUserFavoritesItem(NewUserFavoritesItem())
}

func NewUserFavoritesItem() *sUserFavoritesItem {
	return &sUserFavoritesItem{}
}

// Get 读取兑换码
func (s *sUserFavoritesItem) Get(ctx context.Context, id any) (out *entity.UserFavoritesItem, err error) {
	var list []*entity.UserFavoritesItem
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条兑换码
func (s *sUserFavoritesItem) Gets(ctx context.Context, id any) (list []*entity.UserFavoritesItem, err error) {
	err = dao.UserFavoritesItem.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sUserFavoritesItem) Find(ctx context.Context, in *do.UserFavoritesItemListInput) (out []*entity.UserFavoritesItem, err error) {
	out, err = dao.UserFavoritesItem.Find(ctx, in)

	return out, err
}

// Find 查询数据
func (s *sUserFavoritesItem) FindOne(ctx context.Context, in *do.UserFavoritesItemListInput) (out *entity.UserFavoritesItem, err error) {
	out, err = dao.UserFavoritesItem.FindOne(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserFavoritesItem) List(ctx context.Context, in *do.UserFavoritesItemListInput) (out *do.UserFavoritesItemListOutput, err error) {
	out, err = dao.UserFavoritesItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserFavoritesItem) Add(ctx context.Context, in *do.UserFavoritesItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserFavoritesItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserFavoritesItem) Edit(ctx context.Context, in *do.UserFavoritesItem) (affected int64, err error) {
	_, err = dao.UserFavoritesItem.Edit(ctx, in.FavoritesItemId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserFavoritesItem) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserFavoritesItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetList 读取用户收藏列表
func (s *sUserFavoritesItem) GetList(ctx context.Context, req *do.UserFavoritesItemListInput) (res *do.ProductItemListOutput, err error) {
	// 获取收藏项目列表
	favoritesItemPage, err := dao.UserFavoritesItem.List(ctx, req)
	if err != nil {
		return nil, err
	}
	res = &do.ProductItemListOutput{}

	if err := gconv.Scan(favoritesItemPage, &res); err != nil {
		return nil, err
	}
	if len(res.Items) == 0 {
		return res, nil
	}

	itemIds := make([]uint64, 0, len(favoritesItemPage.Items))

	for i := range res.Items {
		itemIds = append(itemIds, favoritesItemPage.Items[i].ItemId)
	}
	items, errGet := dao.ProductItem.Gets(ctx, itemIds)
	if errGet != nil {
		return nil, errGet
	}
	res.Items = items

	return res, nil
}
