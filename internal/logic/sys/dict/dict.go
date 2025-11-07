package dict

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sDict struct{}

func init() {
	service.RegisterDict(New())
}

func New() *sDict {
	return &sDict{}
}

// Find 查询数据
func (s *sDict) Find(ctx context.Context, in *do.DictBaseListInput) (out []*entity.DictBase, err error) {
	var (
		m = dao.DictBase.Ctx(ctx)
	)

	query := m.Where(in.Where)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// List 分页读取
func (s *sDict) List(ctx context.Context, in *do.DictBaseListInput) (out *do.DictBaseListOutput, err error) {
	list, err := dao.DictBase.List(ctx, in)

	gconv.Scan(list, &out)

	return out, nil
}

// Add 新增
func (s *sDict) Add(ctx context.Context, in *do.DictBase) (out interface{}, err error) {
	_, err = dao.DictBase.Add(ctx, in)
	if err != nil {
		return out, err
	}
	return in.DictId, err
}

// Edit 编辑
func (s *sDict) Edit(ctx context.Context, in *do.DictBase) (out interface{}, err error) {
	_, err = dao.DictBase.Edit(ctx, in.DictId, in)

	return in.DictId, err
}

// Remove 删除多条记录模式
func (s *sDict) Remove(ctx context.Context, id any) (affected int64, err error) {
	one, err := dao.DictBase.Get(ctx, id)

	if one.DictBuildin {
		return affected, gerror.New("系统内置，不可删除！")
	}

	//是否有子项
	count, err := dao.DictItem.Ctx(ctx).Count(do.DictItem{DictId: id})

	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 个项目，不可删除", count))
	}

	affected, err = dao.DictBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
