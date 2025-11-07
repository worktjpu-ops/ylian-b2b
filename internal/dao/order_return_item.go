package dao

import (
	"context"
	"database/sql"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// internalOrderReturnItemDao is internal type for wrapping internal DAO implements.
type internalOrderReturnItemDao = *internal.OrderReturnItemDao

// orderReturnItemDao is the data access object for table trade_order_return_item.
// You can define custom methods on it to extend its functionality as you wish.
type orderReturnItemDao struct {
	internalOrderReturnItemDao
}

var (
	// OrderReturnItem is globally public accessible object for table trade_order_return_item operations.
	OrderReturnItem = orderReturnItemDao{
		internal.NewOrderReturnItemDao(),
	}
)

// Get 读取一条记录
func (dao *orderReturnItemDao) Get(ctx context.Context, id any) (one *entity.OrderReturnItem, err error) {
	var entitys []*entity.OrderReturnItem
	entitys, err = dao.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entitys) > 0 {
		one = entitys[0]
	}

	return one, err
}

// Gets 读取多条记录
func (dao *orderReturnItemDao) Gets(ctx context.Context, id any) (entitys []*entity.OrderReturnItem, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *orderReturnItemDao) Find(ctx context.Context, in *do.OrderReturnItemListInput) (out []*entity.OrderReturnItem, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// FindOne 查询一条数据
func (dao *orderReturnItemDao) FindOne(ctx context.Context, in *do.OrderReturnItemListInput) (one *entity.OrderReturnItem, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.OrderReturnItem
	entitys, err = dao.Find(ctx, in)

	if err != nil {
		return nil, err
	}

	if len(entitys) > 0 {
		one = entitys[0]
	}

	return one, err
}

// Find 查询字段数据
func (dao *orderReturnItemDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.OrderReturnItemListInput) (out gdb.Result, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Fields(fieldNamesOrMapStruct).Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	out, err = query.All()

	if err != nil {
		return out, err
	}

	return out, nil
}

// FindKey 查询主键数据
func (dao *orderReturnItemDao) FindKey(ctx context.Context, in *do.OrderReturnItemListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().OrderReturnItemId, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().OrderReturnItemId].IsEmpty() {
			out = append(out, record[dao.Columns().OrderReturnItemId])
		}
	}

	return out, err
}

// List 分页读取
func (dao *orderReturnItemDao) List(ctx context.Context, in *do.OrderReturnItemListInput) (out *do.OrderReturnItemListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.OrderReturnItemListOutput{
		Items: make([]*entity.OrderReturnItem, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// Add 新增
func (dao *orderReturnItemDao) Add(ctx context.Context, in *do.OrderReturnItem) (lastInsertId int64, err error) {
	data := do.OrderReturnItem{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *orderReturnItemDao) Edit(ctx context.Context, id any, in *do.OrderReturnItem) (int64, error) {
	data := do.OrderReturnItem{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *orderReturnItemDao) EditWhere(ctx context.Context, where *do.OrderReturnItemListInput, in *do.OrderReturnItem) (int64, error) {
	data := do.OrderReturnItem{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *orderReturnItemDao) Save(ctx context.Context, in *do.OrderReturnItem) (affected int64, err error) {
	data := do.OrderReturnItem{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *orderReturnItemDao) Saves(ctx context.Context, in []*do.OrderReturnItem) (affected int64, err error) {
	data := []do.OrderReturnItem{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OmitNil().OnConflict(dao.Columns().OrderReturnItemId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *orderReturnItemDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *orderReturnItemDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *orderReturnItemDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *orderReturnItemDao) RemoveWhere(ctx context.Context, where *do.OrderReturnItemListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *orderReturnItemDao) Count(ctx context.Context, in *do.OrderReturnItemListInput) (count int, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	//记录数
	count, err = query.Count()

	if err != nil {
		return 0, err
	}

	return count, nil
}
