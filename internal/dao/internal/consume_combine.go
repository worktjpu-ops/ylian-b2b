package internal

import (
	"context"
	"database/sql"
	"math"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// ConsumeCombineDao is the data access object for table pay_consume_combine.
type ConsumeCombineDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns ConsumeCombineColumns // columns contains all the column names of Table for convenient usage.
}

// ConsumeCombineColumns defines and stores column names for table pay_consume_combine.
type ConsumeCombineColumns struct {
	CtcId      string // 交易编号-每次支付重新生成
	OrderIds   string // 订单编号(DOT),最多支32 个
	ExtParam   string // 预留字段，扩展参数
	CreatedAt  string // 创建时间
	UpdatedAt  string // 更新时间
	PrimaryKey string // 主键
}

// consumeCombineColumns holds the columns for table pay_consume_combine.
var consumeCombineColumns = ConsumeCombineColumns{
	CtcId:      "ctc_id",
	OrderIds:   "order_ids",
	ExtParam:   "ext_param",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	PrimaryKey: "ctc_id",
}

// NewConsumeCombineDao creates and returns a new DAO object for table data access.
func NewConsumeCombineDao() *ConsumeCombineDao {
	return &ConsumeCombineDao{
		group:   "pay",
		table:   "pay_consume_combine",
		columns: consumeCombineColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConsumeCombineDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConsumeCombineDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConsumeCombineDao) Columns() ConsumeCombineColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConsumeCombineDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConsumeCombineDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConsumeCombineDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ConsumeCombineDao) Get(ctx context.Context, id any) (one *entity.ConsumeCombine, err error) {
	var entitys []*entity.ConsumeCombine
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
func (dao *ConsumeCombineDao) Gets(ctx context.Context, id any) (entitys []*entity.ConsumeCombine, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ConsumeCombineDao) Find(ctx context.Context, in *do.ConsumeCombineListInput) (out []*entity.ConsumeCombine, err error) {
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
func (dao *ConsumeCombineDao) FindOne(ctx context.Context, in *do.ConsumeCombineListInput) (one *entity.ConsumeCombine, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ConsumeCombine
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
func (dao *ConsumeCombineDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ConsumeCombineListInput) (out gdb.Result, err error) {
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
func (dao *ConsumeCombineDao) FindKey(ctx context.Context, in *do.ConsumeCombineListInput) (out []interface{}, err error) {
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
func (dao *ConsumeCombineDao) List(ctx context.Context, in *do.ConsumeCombineListInput) (out *do.ConsumeCombineListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ConsumeCombineListOutput{
		Items: make([]*entity.ConsumeCombine, 0),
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
func (dao *ConsumeCombineDao) Add(ctx context.Context, in *do.ConsumeCombine) (lastInsertId int64, err error) {
	data := do.ConsumeCombine{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ConsumeCombineDao) Edit(ctx context.Context, id any, in *do.ConsumeCombine) (int64, error) {
	data := do.ConsumeCombine{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ConsumeCombineDao) EditWhere(ctx context.Context, where *do.ConsumeCombineListInput, in *do.ConsumeCombine) (int64, error) {
	data := do.ConsumeCombine{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ConsumeCombineDao) Save(ctx context.Context, in *do.ConsumeCombine) (affected int64, err error) {
	data := do.ConsumeCombine{}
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
func (dao *ConsumeCombineDao) Saves(ctx context.Context, in []*do.ConsumeCombine) (affected int64, err error) {
	data := []do.ConsumeCombine{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	res, err := dao.Ctx(ctx).Data(data).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *ConsumeCombineDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ConsumeCombineDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ConsumeCombineDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ConsumeCombineDao) RemoveWhere(ctx context.Context, where *do.ConsumeCombineListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ConsumeCombineDao) Count(ctx context.Context, in *do.ConsumeCombineListInput) (count int, err error) {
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
