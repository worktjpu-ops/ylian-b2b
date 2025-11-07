package feedback

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sFeedbackBase struct{}

func init() {
	service.RegisterFeedbackBase(NewFeedbackBase())
}

func NewFeedbackBase() *sFeedbackBase {
	return &sFeedbackBase{}
}

// Find 查询数据
func (s *sFeedbackBase) Find(ctx context.Context, in *do.FeedbackBaseListInput) (out []*entity.FeedbackBase, err error) {
	out, err = dao.FeedbackBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sFeedbackBase) List(ctx context.Context, in *do.FeedbackBaseListInput) (out *do.FeedbackBaseListOutput, err error) {
	out, err = dao.FeedbackBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sFeedbackBase) Add(ctx context.Context, in *do.FeedbackBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.FeedbackBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sFeedbackBase) Edit(ctx context.Context, in *do.FeedbackBase) (affected int64, err error) {
	_, err = dao.FeedbackBase.Edit(ctx, in.FeedbackId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sFeedbackBase) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.FeedbackBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
