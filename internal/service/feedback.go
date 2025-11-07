package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IFeedbackBase interface {
		Find(ctx context.Context, in *do.FeedbackBaseListInput) (out []*entity.FeedbackBase, err error)
		List(ctx context.Context, in *do.FeedbackBaseListInput) (out *do.FeedbackBaseListOutput, err error)
		Add(ctx context.Context, in *do.FeedbackBase) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.FeedbackBase) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IFeedbackCategory interface {
		Find(ctx context.Context, in *do.FeedbackCategoryListInput) (out []*entity.FeedbackCategory, err error)
		List(ctx context.Context, in *do.FeedbackCategoryListInput) (out *do.FeedbackCategoryListOutput, err error)
		Add(ctx context.Context, in *do.FeedbackCategory) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.FeedbackCategory) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IFeedbackType interface {
		Find(ctx context.Context, in *do.FeedbackTypeListInput) (out []*entity.FeedbackType, err error)
		List(ctx context.Context, in *do.FeedbackTypeListInput) (out *do.FeedbackTypeListOutput, err error)
		Add(ctx context.Context, in *do.FeedbackType) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.FeedbackType) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localFeedbackType     IFeedbackType
	localFeedbackBase     IFeedbackBase
	localFeedbackCategory IFeedbackCategory
)

func FeedbackBase() IFeedbackBase {
	if localFeedbackBase == nil {
		panic("implement not found for interface IFeedbackBase, forgot register?")
	}
	return localFeedbackBase
}

func RegisterFeedbackBase(i IFeedbackBase) {
	localFeedbackBase = i
}

func FeedbackCategory() IFeedbackCategory {
	if localFeedbackCategory == nil {
		panic("implement not found for interface IFeedbackCategory, forgot register?")
	}
	return localFeedbackCategory
}

func RegisterFeedbackCategory(i IFeedbackCategory) {
	localFeedbackCategory = i
}

func FeedbackType() IFeedbackType {
	if localFeedbackType == nil {
		panic("implement not found for interface IFeedbackType, forgot register?")
	}
	return localFeedbackType
}

func RegisterFeedbackType(i IFeedbackType) {
	localFeedbackType = i
}
