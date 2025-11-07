package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sLogisticsMapSub struct{}

func init() {
	service.RegisterLogisticsMapSub(NewLogisticsMapSub())
}

func NewLogisticsMapSub() *sLogisticsMapSub {
	return &sLogisticsMapSub{}
}

// Get 读取订单
func (s *sLogisticsMapSub) Get(ctx context.Context, logisticId string) (out *entity.LogisticsMapSub, err error) {
	var list []*entity.LogisticsMapSub
	list, err = s.Gets(ctx, logisticId)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sLogisticsMapSub) Gets(ctx context.Context, logisticId string) (list []*entity.LogisticsMapSub, err error) {
	list, err = dao.LogisticsMapSub.Gets(ctx, logisticId)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sLogisticsMapSub) Find(ctx context.Context, in *do.LogisticsMapSubListInput) (out []*entity.LogisticsMapSub, err error) {
	out, err = dao.LogisticsMapSub.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sLogisticsMapSub) List(ctx context.Context, in *do.LogisticsMapSubListInput) (out *do.LogisticsMapSubListOutput, err error) {
	out, err = dao.LogisticsMapSub.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sLogisticsMapSub) Add(ctx context.Context, in *do.LogisticsMapSub) (lastInsertId int64, err error) {
	lastInsertId, err = dao.LogisticsMapSub.Save(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sLogisticsMapSub) Edit(ctx context.Context, in *do.LogisticsMapSub) (affected int64, err error) {
	_, err = dao.LogisticsMapSub.Save(ctx, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sLogisticsMapSub) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.LogisticsMapSub.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
