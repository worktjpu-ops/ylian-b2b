package global

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"yinglianai.com/utility/core/ml"
)

// IDBWrapper db 包装通用方法
type IDBWrapper interface {
	DB() gdb.DB
	Table() string
	Group() string
	Ctx(ctx context.Context) *gdb.Model
	Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error)
}

// CommonWrapper 基础 dao 提供便利的 curd 等系列操作
type CommonWrapper[E any] struct {
	IDBWrapper
	Pri string
}

// Get 根据 pri id 获取一条记录
func (w *CommonWrapper[E]) Get(ctx context.Context, id any) (e E, err error) {
	err = w.Ctx(ctx).Where(w.Pri, id).Limit(1).Scan(&e)
	return e, err
}

// Add 新增一条或多条记录
func (w *CommonWrapper[E]) Add(ctx context.Context, data ...any) (lastInsertId int64, err error) {
	return w.Ctx(ctx).OmitNil().InsertAndGetId(data...)
}

// Edit 根据主键编辑一条数据
func (w *CommonWrapper[E]) Edit(ctx context.Context, id any, data ...any) (int64, error) {
	return w.Ctx(ctx).OmitNil().Where(w.Pri, id).UpdateAndGetAffected(data...)
}

// Save 保存一条或多条数据
func (w *CommonWrapper[E]) Save(ctx context.Context, data ...any) (affected int64, err error) {
	res, err := w.Ctx(ctx).OnConflict(w.Pri).OmitNil().Save(data...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Remove 根据主键删除
func (w *CommonWrapper[E]) Remove(ctx context.Context, id any) (int64, error) {
	res, err := w.Ctx(ctx).Where(w.Pri, id).Delete()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Filter 公共过滤条件，返回的 *gdb.Model 可继续加 where 或其他操作然后 .Scan 等等
func (w *CommonWrapper[E]) Filter(ctx context.Context, in *ml.BaseList, where ...any) *gdb.Model {
	query := w.Ctx(ctx)
	if in != nil {
		query = ml.BuildWhere(w.Ctx(ctx), in.WhereLike, in.WhereExt)
		query = ml.BuildOrder(query, in.Sidx, in.Sort)
		if len(in.Order) > 0 {
			for _, it := range in.Order {
				query = ml.BuildOrder(query, it.Sidx, it.Sort)
			}
		}
	}
	if len(where) > 0 {
		if len(where) > 1 {
			query = query.Where(where[0], where[1:]...)
		} else {
			query = query.Where(where[0])
		}
	}

	return query
}

// EditWhere 根据Where条件编辑
func (w *CommonWrapper[E]) EditWhere(ctx context.Context, in *ml.BaseList, dataAndWhere ...any) (int64, error) {
	return w.Filter(ctx, in).OmitNil().UpdateAndGetAffected(dataAndWhere...)
}

// RemoveWhere 根据Where条件删除
func (w *CommonWrapper[E]) RemoveWhere(ctx context.Context, in *ml.BaseList, where any) (int64, error) {
	res, err := w.Filter(ctx, in, where).Delete()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Find 查询多条数据
func (w *CommonWrapper[E]) Find(ctx context.Context, in *ml.BaseList, where any) (out []E, err error) {
	err = w.Filter(ctx, in, where).Scan(&out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FindOne 查询一条数据
func (w *CommonWrapper[E]) FindOne(ctx context.Context, in *ml.BaseList, where any) (out E, err error) {
	err = w.Filter(ctx, in, where).Scan(&out)
	return out, err
}

// List 分页读取
func (w *CommonWrapper[E]) List(ctx context.Context, in *ml.BaseList, where any) (out *ml.Pagination[E], err error) {
	out = &ml.Pagination[E]{Items: make([]E, 0), Page: in.Page, Size: in.Size}

	err = w.Filter(ctx, in, where).Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil {
		return out, err
	}
	return out, nil
}

// Count 查询数据记录
func (w *CommonWrapper[E]) Count(ctx context.Context, in *ml.BaseList, where any) (count int, err error) {
	query := w.Filter(ctx, in, where)
	count, err = query.Count()
	if err != nil {
		return 0, err
	}
	return count, nil
}
