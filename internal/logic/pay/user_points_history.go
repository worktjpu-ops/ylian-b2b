package pay

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserPointsHistory struct{}

func init() {
	service.RegisterUserPointsHistory(NewUserPointsHistory())
}

func NewUserPointsHistory() *sUserPointsHistory {
	return &sUserPointsHistory{}
}

// Find 查询数据
func (s *sUserPointsHistory) Find(ctx context.Context, in *do.UserPointsHistoryListInput) (out []*entity.UserPointsHistory, err error) {
	out, err = dao.UserPointsHistory.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserPointsHistory) List(ctx context.Context, in *do.UserPointsHistoryListInput) (out *do.UserPointsHistoryListOutput, err error) {
	out, err = dao.UserPointsHistory.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserPointsHistory) Add(ctx context.Context, in *do.UserPointsHistory) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserPointsHistory.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserPointsHistory) Edit(ctx context.Context, in *do.UserPointsHistory) (affected int64, err error) {
	_, err = dao.UserPointsHistory.Edit(ctx, in.UserId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserPointsHistory) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.UserPointsHistory.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
