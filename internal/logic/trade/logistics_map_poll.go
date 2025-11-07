package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sLogisticsMapPoll struct{}

func init() {
	service.RegisterLogisticsMapPoll(NewLogisticsMapPoll())
}

func NewLogisticsMapPoll() *sLogisticsMapPoll {
	return &sLogisticsMapPoll{}
}

// Get 读取订单
func (s *sLogisticsMapPoll) Get(ctx context.Context, logisticId string) (out *entity.LogisticsMapPoll, err error) {
	var list []*entity.LogisticsMapPoll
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
func (s *sLogisticsMapPoll) Gets(ctx context.Context, logisticId string) (list []*entity.LogisticsMapPoll, err error) {
	list, err = dao.LogisticsMapPoll.Gets(ctx, logisticId)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sLogisticsMapPoll) Find(ctx context.Context, in *do.LogisticsMapPollListInput) (out []*entity.LogisticsMapPoll, err error) {
	out, err = dao.LogisticsMapPoll.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sLogisticsMapPoll) List(ctx context.Context, in *do.LogisticsMapPollListInput) (out *do.LogisticsMapPollListOutput, err error) {
	out, err = dao.LogisticsMapPoll.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sLogisticsMapPoll) Add(ctx context.Context, in *do.LogisticsMapPoll) (lastInsertId int64, err error) {
	lastInsertId, err = dao.LogisticsMapPoll.Save(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sLogisticsMapPoll) Edit(ctx context.Context, in *do.LogisticsMapPoll) (affected int64, err error) {
	_, err = dao.LogisticsMapPoll.Save(ctx, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sLogisticsMapPoll) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.LogisticsMapPoll.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
