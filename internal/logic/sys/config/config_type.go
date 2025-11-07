package config

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sConfigType struct{}

func init() {
	service.RegisterConfigType(NewType())
}

func NewType() *sConfigType {
	return &sConfigType{}
}

// Find 查询数据
func (s *sConfigType) Find(ctx context.Context, in *do.ConfigTypeListInput) (out []*entity.ConfigType, err error) {
	out, err = dao.ConfigType.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sConfigType) List(ctx context.Context, in *do.ConfigTypeListInput) (out *do.ConfigTypeListOutput, err error) {
	out, err = dao.ConfigType.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sConfigType) Add(ctx context.Context, in *do.ConfigType) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ConfigType.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sConfigType) Edit(ctx context.Context, in *do.ConfigType) (affected int64, err error) {
	affected, err = dao.ConfigType.Edit(ctx, in.ConfigTypeId, in)

	if err != nil {
		return 0, err
	}

	return
}

// Remove 删除多条记录模式
func (s *sConfigType) Remove(ctx context.Context, id any) (affected int64, err error) {
	one, err := dao.ConfigType.Get(ctx, id)

	if one.ConfigTypeBuildin {
		return 0, gerror.New("系统内置，不可删除")
	}

	count, err := dao.ConfigBase.Count(ctx, nil, do.ConfigBase{ConfigTypeId: id})

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条配置使用，不可删除", count))
	}

	affected, err = dao.ConfigType.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
