package trade

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderItemInfo struct{}

func init() {
	service.RegisterOrderItemInfo(NewOrderItemInfo())
}

func NewOrderItemInfo() *sOrderItemInfo {
	return &sOrderItemInfo{}
}

// Get 读取订单
func (s *sOrderItemInfo) Get(ctx context.Context, id any) (out *entity.OrderItemInfo, err error) {
	var list []*entity.OrderItemInfo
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
func (s *sOrderItemInfo) Gets(ctx context.Context, id any) (list []*entity.OrderItemInfo, err error) {
	err = dao.OrderItemInfo.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderItemInfo) Find(ctx context.Context, in *do.OrderItemInfoListInput) (out []*entity.OrderItemInfo, err error) {
	out, err = dao.OrderItemInfo.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderItemInfo) List(ctx context.Context, in *do.OrderItemInfoListInput) (out *do.OrderItemInfoListOutput, err error) {
	out, err = dao.OrderItemInfo.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderItemInfo) Add(ctx context.Context, in *do.OrderItemInfo) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderItemInfo.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderItemInfo) Edit(ctx context.Context, in *do.OrderItemInfo) (affected int64, err error) {
	_, err = dao.OrderItemInfo.Edit(ctx, in.OrderItemId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderItemInfo) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderItemInfo.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Save 保存
func (s *sOrderItemInfo) Save(ctx context.Context, in *do.OrderItemInfo) (affected int64, err error) {
	return dao.OrderItemInfo.Save(ctx, in)
}

// Saves 保存
func (s *sOrderItemInfo) Saves(ctx context.Context, in []*do.OrderItemInfo) (affected int64, err error) {
	return dao.OrderItemInfo.Saves(ctx, in)
}

// GetOrderItemInfoVo 获取
func (s *sOrderItemInfo) GetOrderItemInfoVo(ctx context.Context, orderItemIds []uint64) (map[uint64]*model.OrderItemInfoVo, error) {
	if len(orderItemIds) == 0 {
		return nil, nil
	}
	orderItemInfoMp := make(map[uint64]*model.OrderItemInfoVo, 0)
	orderItemInfos, errOrderItemInfo := s.Find(ctx, &do.OrderItemInfoListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.OrderItemInfo.Columns().OrderItemId, Val: orderItemIds, Symbol: ml.IN},
			},
		},
	})
	if errOrderItemInfo != nil {
		return nil, errOrderItemInfo
	}
	for _, item := range orderItemInfos {
		vo := &model.OrderItemInfoVo{}
		if errScan := gconv.Scan(item, &vo); errScan != nil {
			return nil, errScan
		}
		orderItemInfoMp[vo.OrderItemId] = vo
	}
	return orderItemInfoMp, nil
}
