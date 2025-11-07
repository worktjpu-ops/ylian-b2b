package stock

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sWarehouseItem struct{}

func init() {
	service.RegisterWarehouseItem(NewWarehouseItem())
}

func NewWarehouseItem() *sWarehouseItem {
	return &sWarehouseItem{}
}

// Get 读取订单
func (s *sWarehouseItem) Get(ctx context.Context, id any) (out *entity.WarehouseItem, err error) {
	var list []*entity.WarehouseItem
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sWarehouseItem) Gets(ctx context.Context, id any) (list []*entity.WarehouseItem, err error) {
	err = dao.WarehouseItem.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sWarehouseItem) Find(ctx context.Context, in *model.WarehouseItemListInput) (out []*entity.WarehouseItem, err error) {
	out, err = dao.WarehouseItem.Find(ctx, &in.BaseList, in.Where)

	return out, err
}

// List 分页读取
func (s *sWarehouseItem) List(ctx context.Context, in *model.WarehouseItemListInput) (out *model.WarehouseItemListOutput, err error) {
	out, err = dao.WarehouseItem.List(ctx, &in.BaseList, in.Where)

	return out, err
}

// Add 新增
func (s *sWarehouseItem) Add(ctx context.Context, in *do.WarehouseItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.WarehouseItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sWarehouseItem) Edit(ctx context.Context, in *do.WarehouseItem) (affected int64, err error) {
	_, err = dao.WarehouseItem.Edit(ctx, in.Id, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sWarehouseItem) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.WarehouseItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetSkuWarehouseItemMp 获取订单商品对应的仓库商品
func (s *sWarehouseItem) GetSkuWarehouseItemMp(ctx context.Context, itemIds []uint64) (map[uint64][]*entity.WarehouseItem, error) {
	res, err := dao.WarehouseItem.Find(ctx, nil, do.WarehouseItem{
		ItemId: itemIds,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uint64][]*entity.WarehouseItem)
	for _, item := range res {
		id := uint64(item.ItemId)
		if _, ok := out[id]; !ok {
			out[id] = make([]*entity.WarehouseItem, 0)
		}
		out[id] = append(out[id], item)
	}
	return out, nil
}
