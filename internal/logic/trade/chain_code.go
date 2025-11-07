package trade

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sChainCode struct{}

func init() {
	service.RegisterChainCode(NewChainCode())
}

func NewChainCode() *sChainCode {
	return &sChainCode{}
}

// Get 读取兑换码
func (s *sChainCode) Get(ctx context.Context, id any) (out *entity.ChainCode, err error) {
	var list []*entity.ChainCode
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条兑换码
func (s *sChainCode) Gets(ctx context.Context, id any) (list []*entity.ChainCode, err error) {
	err = dao.ChainCode.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sChainCode) Find(ctx context.Context, in *do.ChainCodeListInput) (out []*entity.ChainCode, err error) {
	out, err = dao.ChainCode.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sChainCode) List(ctx context.Context, in *do.ChainCodeListInput) (out *do.ChainCodeListOutput, err error) {
	out, err = dao.ChainCode.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sChainCode) Add(ctx context.Context, in *do.ChainCode) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ChainCode.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sChainCode) Edit(ctx context.Context, in *do.ChainCode) (affected int64, err error) {
	_, err = dao.ChainCode.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sChainCode) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.ChainCode.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
