package feedback

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sFeedbackCategory struct{}

func init() {
	service.RegisterFeedbackCategory(NewFeedbackCategory())
}

func NewFeedbackCategory() *sFeedbackCategory {
	return &sFeedbackCategory{}
}

// Find 查询数据
func (s *sFeedbackCategory) Find(ctx context.Context, in *do.FeedbackCategoryListInput) (out []*entity.FeedbackCategory, err error) {
	out, err = dao.FeedbackCategory.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sFeedbackCategory) List(ctx context.Context, in *do.FeedbackCategoryListInput) (out *do.FeedbackCategoryListOutput, err error) {
	out, err = dao.FeedbackCategory.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sFeedbackCategory) Add(ctx context.Context, in *do.FeedbackCategory) (lastInsertId int64, err error) {
	lastInsertId, err = dao.FeedbackCategory.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sFeedbackCategory) Edit(ctx context.Context, in *do.FeedbackCategory) (affected int64, err error) {
	_, err = dao.FeedbackCategory.Edit(ctx, in.FeedbackCategoryId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sFeedbackCategory) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.FeedbackCategory.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
