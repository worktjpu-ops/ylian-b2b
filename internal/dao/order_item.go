package dao

import (
	"context"
	"database/sql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"math"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// internalOrderItemDao is internal type for wrapping internal DAO implements.
type internalOrderItemDao = *internal.OrderItemDao

// orderItemDao is the data access object for table trade_order_item.
// You can define custom methods on it to extend its functionality as you wish.
type orderItemDao struct {
	internalOrderItemDao
}

var (
	// OrderItem is globally public accessible object for table trade_order_item operations.
	OrderItem = orderItemDao{
		internal.NewOrderItemDao(),
	}
)

// Get 读取一条记录
func (dao *orderItemDao) Get(ctx context.Context, id any) (one *entity.OrderItem, err error) {
	var entitys []*entity.OrderItem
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
func (dao *orderItemDao) Gets(ctx context.Context, id any) (entitys []*entity.OrderItem, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *orderItemDao) Find(ctx context.Context, in *do.OrderItemListInput) (out []*entity.OrderItem, err error) {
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
func (dao *orderItemDao) FindOne(ctx context.Context, in *do.OrderItemListInput) (one *entity.OrderItem, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.OrderItem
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
func (dao *orderItemDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.OrderItemListInput) (out gdb.Result, err error) {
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
func (dao *orderItemDao) FindKey(ctx context.Context, in *do.OrderItemListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().PrimaryKey, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().PrimaryKey].IsEmpty() {
			out = append(out, record[dao.Columns().PrimaryKey])
		}
	}

	return out, err
}

// List 分页读取
func (dao *orderItemDao) List(ctx context.Context, in *do.OrderItemListInput) (out *do.OrderItemListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.OrderItemListOutput{
		Items: make([]*entity.OrderItem, 0),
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
func (dao *orderItemDao) Add(ctx context.Context, in *do.OrderItem) (lastInsertId int64, err error) {
	data := do.OrderItem{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.Columns().OrderItemId).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *orderItemDao) Edit(ctx context.Context, id any, in *do.OrderItem) (int64, error) {
	data := do.OrderItem{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *orderItemDao) EditWhere(ctx context.Context, where *do.OrderItemListInput, in *do.OrderItem) (int64, error) {
	data := do.OrderItem{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *orderItemDao) Save(ctx context.Context, in *do.OrderItem) (affected int64, err error) {
	if g.NewVar(in.OrderItemId).IsEmpty() {
		in.OrderItemId = nil
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().OrderItemId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *orderItemDao) Saves(ctx context.Context, in []*do.OrderItem) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].OrderItemId).IsEmpty() {
			in[i].OrderItemId = nil
		}
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().OrderItemId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *orderItemDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *orderItemDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *orderItemDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// RemoveWhere 根据Where条件删除
func (dao *orderItemDao) RemoveWhere(ctx context.Context, where *do.OrderItemListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *orderItemDao) Count(ctx context.Context, in *do.OrderItemListInput) (count int, err error) {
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

// StatOrderBuyerStore 统计买家店铺订单商品数量
func (dao *orderItemDao) StatOrderBuyerStore(ctx context.Context, in *do.OrderItemListInput) (out []*model.StatOrderBuyerStore, err error) {
	sub := dao.DB().Model("trade_order_item").Safe().Ctx(ctx).
		Group("item_id,buyer_store_id").
		Fields("item_id,buyer_store_id,sum(order_item_quantity) as order_item_quantity")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)
	// 对象转换
	if err := sub.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// StatOrderTradeCount 统计交易次数
func (dao *orderItemDao) StatOrderTradeCount(ctx context.Context, in *do.OrderItemListInput) (out []*model.StatOrderTradeCount, err error) {
	sub := dao.Ctx(ctx).
		Group("store_id, order_id, buyer_store_id").
		Fields("store_id, order_id, buyer_store_id")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	query := dao.DB().Model("? as A", sub).Safe().Ctx(ctx).Group("store_id, buyer_store_id").
		Fields("store_id, buyer_store_id, count(order_id) as trade_num").
		Order("trade_num desc")
	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}
