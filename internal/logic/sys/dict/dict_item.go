package dict

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sDictItem struct{}

func init() {
	service.RegisterDictItem(NewItem())
}

func NewItem() *sDictItem {
	return &sDictItem{}
}

// Find 查询数据
func (s *sDictItem) Find(ctx context.Context, in *do.DictItemListInput) (out []*entity.DictItem, err error) {
	var (
		m = dao.DictItem.Ctx(ctx)
	)

	query := m.Where(in.Where)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// List 分页读取
func (s *sDictItem) List(ctx context.Context, in *do.DictItemListInput) (out *do.DictItemListOutput, err error) {
	list, err := dao.DictItem.List(ctx, in)

	gconv.Scan(list, &out)

	return out, nil
}

// Add 新增
func (s *sDictItem) Add(ctx context.Context, in *do.DictItem) (out interface{}, err error) {
	_, err = dao.DictItem.Add(ctx, in)
	if err != nil {
		return out, err
	}
	return in.DictItemId, err
}

// Edit 编辑
func (s *sDictItem) Edit(ctx context.Context, in *do.DictItem) (out interface{}, err error) {
	_, err = dao.DictItem.Edit(ctx, in.DictItemId, in)

	return in.DictItemId, err
}

// Remove 删除多条记录模式
func (s *sDictItem) Remove(ctx context.Context, id any) (affected int64, err error) {
	one, err := dao.DictItem.Get(ctx, id)

	if one.DictItemBuildin {
		return affected, gerror.New("系统内置，不可删除！")
	}

	affected, err = dao.DictItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
