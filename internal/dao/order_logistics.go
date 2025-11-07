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

// internalOrderLogisticsDao is internal type for wrapping internal DAO implements.
type internalOrderLogisticsDao = *internal.OrderLogisticsDao

// orderLogisticsDao is the data access object for table trade_order_logistics.
// You can define custom methods on it to extend its functionality as you wish.
type orderLogisticsDao struct {
	internalOrderLogisticsDao
}

var (
	// OrderLogistics is globally public accessible object for table trade_order_logistics operations.
	OrderLogistics = orderLogisticsDao{
		internal.NewOrderLogisticsDao(),
	}
)

// Get 读取一条记录
func (dao *orderLogisticsDao) Get(ctx context.Context, id any) (one *entity.OrderLogistics, err error) {
	var entitys []*entity.OrderLogistics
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
func (dao *orderLogisticsDao) Gets(ctx context.Context, id any) (entitys []*entity.OrderLogistics, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).Where(dao.Columns().LogisticId, id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *orderLogisticsDao) Find(ctx context.Context, in *do.OrderLogisticsListInput) (out []*entity.OrderLogistics, err error) {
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
func (dao *orderLogisticsDao) FindOne(ctx context.Context, in *do.OrderLogisticsListInput) (one *entity.OrderLogistics, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.OrderLogistics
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
func (dao *orderLogisticsDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.OrderLogisticsListInput) (out gdb.Result, err error) {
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

// List 分页读取
func (dao *orderLogisticsDao) List(ctx context.Context, in *do.OrderLogisticsListInput) (out *do.OrderLogisticsListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.OrderLogisticsListOutput{
		Items: make([]*entity.OrderLogistics, 0),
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
func (dao *orderLogisticsDao) Add(ctx context.Context, in *do.OrderLogistics) (lastInsertId int64, err error) {
	data := do.OrderLogistics{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *orderLogisticsDao) Edit(ctx context.Context, id any, in *do.OrderLogistics) (int64, error) {
	data := do.OrderLogistics{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *orderLogisticsDao) EditWhere(ctx context.Context, where *do.OrderLogisticsListInput, in *do.OrderLogistics) (int64, error) {
	data := do.OrderLogistics{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *orderLogisticsDao) Save(ctx context.Context, in *do.OrderLogistics) (affected int64, err error) {

	res, err := dao.Ctx(ctx).Data(in).OmitNil().OnConflict(dao.Columns().LogisticId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *orderLogisticsDao) Saves(ctx context.Context, in []*do.OrderLogistics) (affected int64, err error) {

	res, err := dao.Ctx(ctx).Data(in).OmitNil().OnConflict(dao.Columns().LogisticId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *orderLogisticsDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *orderLogisticsDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *orderLogisticsDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *orderLogisticsDao) RemoveWhere(ctx context.Context, where *do.OrderLogisticsListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *orderLogisticsDao) Count(ctx context.Context, in *do.OrderLogisticsListInput) (count int, err error) {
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
