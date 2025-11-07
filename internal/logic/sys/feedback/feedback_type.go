package feedback

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sFeedbackType struct{}

func init() {
	service.RegisterFeedbackType(NewFeedbackType())
}

func NewFeedbackType() *sFeedbackType {
	return &sFeedbackType{}
}

// Find 查询数据
func (s *sFeedbackType) Find(ctx context.Context, in *do.FeedbackTypeListInput) (out []*entity.FeedbackType, err error) {
	out, err = dao.FeedbackType.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sFeedbackType) List(ctx context.Context, in *do.FeedbackTypeListInput) (out *do.FeedbackTypeListOutput, err error) {
	out, err = dao.FeedbackType.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sFeedbackType) Add(ctx context.Context, in *do.FeedbackType) (lastInsertId int64, err error) {
	lastInsertId, err = dao.FeedbackType.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sFeedbackType) Edit(ctx context.Context, in *do.FeedbackType) (affected int64, err error) {
	_, err = dao.FeedbackType.Edit(ctx, in.FeedbackTypeId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sFeedbackType) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.FeedbackType.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
