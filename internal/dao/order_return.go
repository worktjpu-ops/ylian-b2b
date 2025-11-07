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

// internalOrderReturnDao is internal type for wrapping internal DAO implements.
type internalOrderReturnDao = *internal.OrderReturnDao

// orderReturnDao is the data access object for table trade_order_return.
// You can define custom methods on it to extend its functionality as you wish.
type orderReturnDao struct {
	internalOrderReturnDao
}

var (
	// OrderReturn is globally public accessible object for table trade_order_return operations.
	OrderReturn = orderReturnDao{
		internal.NewOrderReturnDao(),
	}
)

// Get 读取一条记录
func (dao *orderReturnDao) Get(ctx context.Context, id any) (one *entity.OrderReturn, err error) {
	var entitys []*entity.OrderReturn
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
func (dao *orderReturnDao) Gets(ctx context.Context, id any) (entitys []*entity.OrderReturn, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *orderReturnDao) Find(ctx context.Context, in *do.OrderReturnListInput) (out []*entity.OrderReturn, err error) {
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
func (dao *orderReturnDao) FindOne(ctx context.Context, in *do.OrderReturnListInput) (one *entity.OrderReturn, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.OrderReturn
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
func (dao *orderReturnDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.OrderReturnListInput) (out gdb.Result, err error) {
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
func (dao *orderReturnDao) FindKey(ctx context.Context, in *do.OrderReturnListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().ReturnId, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().ReturnId].IsEmpty() {
			out = append(out, record[dao.Columns().ReturnId])
		}
	}

	return out, err
}

// FindKeyMap 查询主键数据
func (dao *orderReturnDao) FindKeyMap(ctx context.Context, field string, in *do.OrderReturnListInput) (out []gdb.Value, err error) {
	idRes, err := dao.FindFields(ctx, field, in)

	if err != nil {
		return nil, err
	}

	out = make([]gdb.Value, 0)
	for _, record := range idRes {
		if !record[field].IsEmpty() {
			out = append(out, record[field])
		}
	}

	return out, err
}

// List 分页读取
func (dao *orderReturnDao) List(ctx context.Context, in *do.OrderReturnListInput) (out *do.OrderReturnListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.OrderReturnListOutput{
		Items: make([]*entity.OrderReturn, 0),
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
func (dao *orderReturnDao) Add(ctx context.Context, in *do.OrderReturn) (lastInsertId sql.Result, err error) {
	data := do.OrderReturn{}
	if err = gconv.Scan(in, &data); err != nil {
		return nil, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().Insert()
}

// Edit 编辑
func (dao *orderReturnDao) Edit(ctx context.Context, id any, in *do.OrderReturn) (int64, error) {
	data := do.OrderReturn{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *orderReturnDao) EditWhere(ctx context.Context, where *do.OrderReturnListInput, in *do.OrderReturn) (int64, error) {
	data := do.OrderReturn{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *orderReturnDao) Save(ctx context.Context, in *do.OrderReturn) (affected int64, err error) {
	data := do.OrderReturn{}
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
func (dao *orderReturnDao) Saves(ctx context.Context, in []*do.OrderReturn) (affected int64, err error) {
	data := []do.OrderReturn{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OmitNil().OnConflict(dao.Columns().ReturnId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *orderReturnDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *orderReturnDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *orderReturnDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *orderReturnDao) RemoveWhere(ctx context.Context, where *do.OrderReturnListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *orderReturnDao) Count(ctx context.Context, in *do.OrderReturnListInput) (count int, err error) {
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
