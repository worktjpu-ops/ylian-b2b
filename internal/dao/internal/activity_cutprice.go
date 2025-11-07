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

// ActivityCutpriceDao is the data access object for table marketing_activity_cutprice.
type ActivityCutpriceDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns ActivityCutpriceColumns // columns contains all the column names of Table for convenient usage.
}

// ActivityCutpriceColumns defines and stores column names for table marketing_activity_cutprice.
type ActivityCutpriceColumns struct {
	AcId            string // 砍价编号
	ActivityId      string // 砍价商品编号
	UserId          string // 用户编号
	AcSalePrice     string // 砍价后价格
	AcDatetime      string // 创建时间
	OrderId         string // 订单号
	AcMixLimitPrice string // 砍价底价
	AcNum           string // 砍价人数
	Version         string // 版本
	PrimaryKey      string // 主键
}

// activityCutpriceColumns holds the columns for table marketing_activity_cutprice.
var activityCutpriceColumns = ActivityCutpriceColumns{
	AcId:            "ac_id",
	ActivityId:      "activity_id",
	UserId:          "user_id",
	AcSalePrice:     "ac_sale_price",
	AcDatetime:      "ac_datetime",
	OrderId:         "order_id",
	AcMixLimitPrice: "ac_mix_limit_price",
	AcNum:           "ac_num",
	Version:         "version",
	PrimaryKey:      "ac_id",
}

// NewActivityCutpriceDao creates and returns a new DAO object for table data access.
func NewActivityCutpriceDao() *ActivityCutpriceDao {
	return &ActivityCutpriceDao{
		group:   "shop",
		table:   "shop_activity_cutprice",
		columns: activityCutpriceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ActivityCutpriceDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ActivityCutpriceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ActivityCutpriceDao) Columns() ActivityCutpriceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ActivityCutpriceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ActivityCutpriceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ActivityCutpriceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ActivityCutpriceDao) Get(ctx context.Context, id any) (one *entity.ActivityCutprice, err error) {
	var entitys []*entity.ActivityCutprice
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
func (dao *ActivityCutpriceDao) Gets(ctx context.Context, id any) (entitys []*entity.ActivityCutprice, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ActivityCutpriceDao) Find(ctx context.Context, in *do.ActivityCutpriceListInput) (out []*entity.ActivityCutprice, err error) {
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
func (dao *ActivityCutpriceDao) FindOne(ctx context.Context, in *do.ActivityCutpriceListInput) (one *entity.ActivityCutprice, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ActivityCutprice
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
func (dao *ActivityCutpriceDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ActivityCutpriceListInput) (out gdb.Result, err error) {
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
func (dao *ActivityCutpriceDao) FindKey(ctx context.Context, in *do.ActivityCutpriceListInput) (out []interface{}, err error) {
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
func (dao *ActivityCutpriceDao) List(ctx context.Context, in *do.ActivityCutpriceListInput) (out *do.ActivityCutpriceListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ActivityCutpriceListOutput{
		Items: make([]*entity.ActivityCutprice, 0),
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
func (dao *ActivityCutpriceDao) Add(ctx context.Context, in *do.ActivityCutprice) (lastInsertId int64, err error) {
	data := do.ActivityCutprice{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ActivityCutpriceDao) Edit(ctx context.Context, id any, in *do.ActivityCutprice) (int64, error) {
	data := do.ActivityCutprice{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ActivityCutpriceDao) EditWhere(ctx context.Context, where *do.ActivityCutpriceListInput, in *do.ActivityCutprice) (int64, error) {
	data := do.ActivityCutprice{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ActivityCutpriceDao) Save(ctx context.Context, in *do.ActivityCutprice) (affected int64, err error) {
	data := do.ActivityCutprice{}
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
func (dao *ActivityCutpriceDao) Saves(ctx context.Context, in []*do.ActivityCutprice) (affected int64, err error) {
	data := []do.ActivityCutprice{}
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
func (dao *ActivityCutpriceDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ActivityCutpriceDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ActivityCutpriceDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ActivityCutpriceDao) RemoveWhere(ctx context.Context, where *do.ActivityCutpriceListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ActivityCutpriceDao) Count(ctx context.Context, in *do.ActivityCutpriceListInput) (count int, err error) {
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
