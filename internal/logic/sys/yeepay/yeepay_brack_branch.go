package express

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sYeepayBankBranch struct{}

func init() {
	service.RegisterYeepayBankBranch(NewYeepayBankBranch())
}

func NewYeepayBankBranch() *sYeepayBankBranch {
	return &sYeepayBankBranch{}
}

// Get 查询数据
func (s *sYeepayBankBranch) Get(ctx context.Context, id any) (out *entity.YeepayBankBranch, err error) {
	out, err = dao.YeepayBankBranch.Get(ctx, id)

	return out, err
}

// Gets 查询数据
func (s *sYeepayBankBranch) Gets(ctx context.Context, id any) (out []*entity.YeepayBankBranch, err error) {
	out, err = dao.YeepayBankBranch.Gets(ctx, id)

	return out, err
}

// Find 查询数据
func (s *sYeepayBankBranch) Find(ctx context.Context, in *do.YeepayBankBranchListInput) (out []*entity.YeepayBankBranch, err error) {
	out, err = dao.YeepayBankBranch.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sYeepayBankBranch) List(ctx context.Context, in *do.YeepayBankBranchListInput) (out *do.YeepayBankBranchListOutput, err error) {
	out, err = dao.YeepayBankBranch.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sYeepayBankBranch) Add(ctx context.Context, in *do.YeepayBankBranch) (lastInsertId int64, err error) {
	lastInsertId, err = dao.YeepayBankBranch.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sYeepayBankBranch) Edit(ctx context.Context, in *do.YeepayBankBranch) (affected int64, err error) {
	_, err = dao.YeepayBankBranch.Edit(ctx, in.BankId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sYeepayBankBranch) Remove(ctx context.Context, id any) (affected int64, err error) {

	count, err := dao.StoreExpressLogistics.Ctx(ctx).Count(do.StoreExpressLogistics{ExpressId: id})

	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条物流，不可删除", count))
	}

	affected, err = dao.YeepayBankBranch.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
