package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderStateLog struct{}

func init() {
	service.RegisterOrderStateLog(NewOrderStateLog())
}

func NewOrderStateLog() *sOrderStateLog {
	return &sOrderStateLog{}
}

// Get 读取订单
func (s *sOrderStateLog) Get(ctx context.Context, id any) (out *entity.OrderStateLog, err error) {
	var list []*entity.OrderStateLog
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
func (s *sOrderStateLog) Gets(ctx context.Context, id any) (list []*entity.OrderStateLog, err error) {
	err = dao.OrderStateLog.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderStateLog) Find(ctx context.Context, in *do.OrderStateLogListInput) (out []*entity.OrderStateLog, err error) {
	out, err = dao.OrderStateLog.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderStateLog) List(ctx context.Context, in *do.OrderStateLogListInput) (out *do.OrderStateLogListOutput, err error) {
	out, err = dao.OrderStateLog.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderStateLog) Add(ctx context.Context, in *do.OrderStateLog) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderStateLog.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderStateLog) Edit(ctx context.Context, in *do.OrderStateLog) (affected int64, err error) {
	_, err = dao.OrderStateLog.Edit(ctx, in.OrderStateLogId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderStateLog) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderStateLog.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
