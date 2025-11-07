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

// internalOrderInfoDao is internal type for wrapping internal DAO implements.
type internalOrderInfoDao = *internal.OrderInfoDao

// orderInfoDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type orderInfoDao struct {
	internalOrderInfoDao
}

var (
	// OrderInfo is globally public accessible object for table trade_order_info operations.
	OrderInfo = orderInfoDao{
		internal.NewOrderInfoDao(),
	}
)

// Get 读取一条记录
func (dao *orderInfoDao) Get(ctx context.Context, id any) (one *entity.OrderInfo, err error) {
	var entitys []*entity.OrderInfo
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
func (dao *orderInfoDao) Gets(ctx context.Context, id any) (entitys []*entity.OrderInfo, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *orderInfoDao) Find(ctx context.Context, in *do.OrderInfoListInput) (out []*entity.OrderInfo, err error) {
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
func (dao *orderInfoDao) FindOne(ctx context.Context, in *do.OrderInfoListInput) (one *entity.OrderInfo, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.OrderInfo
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
func (dao *orderInfoDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.OrderInfoListInput) (out gdb.Result, err error) {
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
func (dao *orderInfoDao) FindKey(ctx context.Context, in *do.OrderInfoListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().OrderId, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().OrderId].IsEmpty() {
			out = append(out, record[dao.Columns().OrderId])
		}
	}

	return out, err
}

// List 分页读取
func (dao *orderInfoDao) List(ctx context.Context, in *do.OrderInfoListInput) (out *do.OrderInfoListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.OrderInfoListOutput{
		Items: make([]*entity.OrderInfo, 0),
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
func (dao *orderInfoDao) Add(ctx context.Context, in *do.OrderInfo) (lastInsertId int64, err error) {

	res, err := dao.Ctx(ctx).Data(in).OmitNil().Insert()
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Edit 编辑
func (dao *orderInfoDao) Edit(ctx context.Context, id any, in *do.OrderInfo) (int64, error) {
	data := do.OrderInfo{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *orderInfoDao) EditWhere(ctx context.Context, where *do.OrderInfoListInput, in *do.OrderInfo) (int64, error) {
	data := do.OrderInfo{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *orderInfoDao) Save(ctx context.Context, in *do.OrderInfo) (affected int64, err error) {
	data := do.OrderInfo{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OnConflict(dao.Columns().OrderId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *orderInfoDao) Saves(ctx context.Context, in []*do.OrderInfo) (affected int64, err error) {
	data := []do.OrderInfo{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OnConflict(dao.Columns().OrderId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *orderInfoDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *orderInfoDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *orderInfoDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *orderInfoDao) RemoveWhere(ctx context.Context, where *do.OrderInfoListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *orderInfoDao) Count(ctx context.Context, in *do.OrderInfoListInput) (count int, err error) {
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
