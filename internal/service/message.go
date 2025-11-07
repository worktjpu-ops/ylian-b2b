package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IMessageTemplate interface {
		Find(ctx context.Context, in *do.MessageTemplateListInput) (out []*entity.MessageTemplate, err error)
		List(ctx context.Context, in *do.MessageTemplateListInput) (out *do.MessageTemplateListOutput, err error)
		Add(ctx context.Context, in *do.MessageTemplate) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.MessageTemplate) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localMessageTemplate IMessageTemplate
)

func MessageTemplate() IMessageTemplate {
	if localMessageTemplate == nil {
		panic("implement not found for interface IMessageTemplate, forgot register?")
	}
	return localMessageTemplate
}

func RegisterMessageTemplate(i IMessageTemplate) {
	localMessageTemplate = i
}
