package product

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sContractType struct{}

func init() {
	service.RegisterContractType(NewContractType())
}

func NewContractType() *sContractType {
	return &sContractType{}
}

// Find 查询数据
func (s *sContractType) Find(ctx context.Context, in *do.ContractTypeListInput) (out []*entity.ContractType, err error) {
	out, err = dao.ContractType.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sContractType) List(ctx context.Context, in *do.ContractTypeListInput) (out *do.ContractTypeListOutput, err error) {
	out, err = dao.ContractType.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sContractType) Add(ctx context.Context, in *do.ContractType) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ContractType.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sContractType) Edit(ctx context.Context, in *do.ContractType) (affected int64, err error) {
	_, err = dao.ContractType.Edit(ctx, in.ContractTypeId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sContractType) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.ContractType.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
