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

type sExpressBase struct{}

func init() {
	service.RegisterExpressBase(NewExpressBase())
}

func NewExpressBase() *sExpressBase {
	return &sExpressBase{}
}

// Get 查询数据
func (s *sExpressBase) Get(ctx context.Context, id any) (out *entity.ExpressBase, err error) {
	out, err = dao.ExpressBase.Get(ctx, id)

	return out, err
}

// Gets 查询数据
func (s *sExpressBase) Gets(ctx context.Context, id any) (out []*entity.ExpressBase, err error) {
	out, err = dao.ExpressBase.Gets(ctx, id)

	return out, err
}

// Find 查询数据
func (s *sExpressBase) Find(ctx context.Context, in *do.ExpressBaseListInput) (out []*entity.ExpressBase, err error) {
	out, err = dao.ExpressBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sExpressBase) List(ctx context.Context, in *do.ExpressBaseListInput) (out *do.ExpressBaseListOutput, err error) {
	out, err = dao.ExpressBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sExpressBase) Add(ctx context.Context, in *do.ExpressBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ExpressBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sExpressBase) Edit(ctx context.Context, in *do.ExpressBase) (affected int64, err error) {
	_, err = dao.ExpressBase.Edit(ctx, in.ExpressId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sExpressBase) Remove(ctx context.Context, id any) (affected int64, err error) {

	count, err := dao.StoreExpressLogistics.Ctx(ctx).Count(do.StoreExpressLogistics{ExpressId: id})

	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条物流，不可删除", count))
	}

	affected, err = dao.ExpressBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
