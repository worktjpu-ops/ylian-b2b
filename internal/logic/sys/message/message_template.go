package message

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sMessageTemplate struct{}

func init() {
	service.RegisterMessageTemplate(NewMessageTemplate())
}

func NewMessageTemplate() *sMessageTemplate {
	return &sMessageTemplate{}
}

// Find 查询数据
func (s *sMessageTemplate) Find(ctx context.Context, in *do.MessageTemplateListInput) (out []*entity.MessageTemplate, err error) {
	out, err = dao.MessageTemplate.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sMessageTemplate) List(ctx context.Context, in *do.MessageTemplateListInput) (out *do.MessageTemplateListOutput, err error) {
	out, err = dao.MessageTemplate.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sMessageTemplate) Add(ctx context.Context, in *do.MessageTemplate) (lastInsertId int64, err error) {
	lastInsertId, err = dao.MessageTemplate.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sMessageTemplate) Edit(ctx context.Context, in *do.MessageTemplate) (affected int64, err error) {
	_, err = dao.MessageTemplate.Edit(ctx, in.MessageId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sMessageTemplate) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.MessageTemplate.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
