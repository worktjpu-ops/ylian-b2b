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

// UserVoucherDao is the data access object for table shop_user_voucher.
type UserVoucherDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns UserVoucherColumns // columns contains all the column names of Table for convenient usage.
}

// UserVoucherColumns defines and stores column names for table shop_user_voucher.
type UserVoucherColumns struct {
	UserVoucherId         string // 代金券编号
	ActivityId            string // 代金券模版编号
	ActivityName          string // 代金券名称
	VoucherStateId        string // 代金券状态(ENUM):1501-未用;1502-已用;1503-过期;1504-收回
	UserVoucherTime       string // 代金券发放日期
	UserId                string // 所属用户
	OrderId               string // 订单编号
	UserVoucherActivetime string // 使用时间
	VoucherPrice          string // 优惠券可抵扣价格
	VoucherSubtotal       string // 使用优惠券的订单金额
	VoucherStartDate      string // 生效时间
	VoucherEndDate        string // 失效时间
	StoreId               string // 所属店铺编号
	ItemId                string // 单品优惠商品编号(DOT)
	VoucherType           string // 优惠券类型(ENUM): 0-普通优惠券;1-免拼券
	WriteoffCode          string // 线下活动提货码
	ActivityRule          string // 活动规则(JSON):不检索{rule_id:{}, rule_id:{}},统一解析规则{"requirement":{"buy":{"item":[1,2,3],"subtotal":"通过计算修正满足的条件"}},"rule":[{"total":100,"max_num":1,"item":{"1":1,"1200":3}},{"total":200,"max_num":1,"item":{"1":1,"1200":3}}]}
	PrimaryKey            string // 主键
}

// userVoucherColumns holds the columns for table shop_user_voucher.
var userVoucherColumns = UserVoucherColumns{
	UserVoucherId:         "user_voucher_id",
	ActivityId:            "activity_id",
	ActivityName:          "activity_name",
	VoucherStateId:        "voucher_state_id",
	UserVoucherTime:       "user_voucher_time",
	UserId:                "user_id",
	OrderId:               "order_id",
	UserVoucherActivetime: "user_voucher_activetime",
	VoucherPrice:          "voucher_price",
	VoucherSubtotal:       "voucher_subtotal",
	VoucherStartDate:      "voucher_start_date",
	VoucherEndDate:        "voucher_end_date",
	StoreId:               "store_id",
	ItemId:                "item_id",
	VoucherType:           "voucher_type",
	WriteoffCode:          "writeoff_code",
	ActivityRule:          "activity_rule",
	PrimaryKey:            "user_voucher_id",
}

// NewUserVoucherDao creates and returns a new DAO object for table data access.
func NewUserVoucherDao() *UserVoucherDao {
	return &UserVoucherDao{
		group:   "shop",
		table:   "shop_user_voucher",
		columns: userVoucherColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserVoucherDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserVoucherDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserVoucherDao) Columns() UserVoucherColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserVoucherDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserVoucherDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserVoucherDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *UserVoucherDao) Get(ctx context.Context, id any) (one *entity.UserVoucher, err error) {
	var entitys []*entity.UserVoucher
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
func (dao *UserVoucherDao) Gets(ctx context.Context, id any) (entitys []*entity.UserVoucher, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *UserVoucherDao) Find(ctx context.Context, in *do.UserVoucherListInput) (out []*entity.UserVoucher, err error) {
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
func (dao *UserVoucherDao) FindOne(ctx context.Context, in *do.UserVoucherListInput) (one *entity.UserVoucher, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.UserVoucher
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
func (dao *UserVoucherDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.UserVoucherListInput) (out gdb.Result, err error) {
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
func (dao *UserVoucherDao) FindKey(ctx context.Context, in *do.UserVoucherListInput) (out []interface{}, err error) {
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
func (dao *UserVoucherDao) List(ctx context.Context, in *do.UserVoucherListInput) (out *do.UserVoucherListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.UserVoucherListOutput{}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return nil, err1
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
func (dao *UserVoucherDao) Add(ctx context.Context, in *do.UserVoucher) (lastInsertId int64, err error) {
	data := do.UserVoucher{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *UserVoucherDao) Edit(ctx context.Context, id any, in *do.UserVoucher) (int64, error) {
	data := do.UserVoucher{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *UserVoucherDao) EditWhere(ctx context.Context, where *do.UserVoucherListInput, in *do.UserVoucher) (int64, error) {
	data := do.UserVoucher{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *UserVoucherDao) Save(ctx context.Context, in *do.UserVoucher) (affected int64, err error) {
	data := do.UserVoucher{}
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
func (dao *UserVoucherDao) Saves(ctx context.Context, in []*do.UserVoucher) (affected int64, err error) {
	data := []do.UserVoucher{}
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
func (dao *UserVoucherDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *UserVoucherDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *UserVoucherDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *UserVoucherDao) RemoveWhere(ctx context.Context, where *do.UserVoucherListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *UserVoucherDao) Count(ctx context.Context, in *do.UserVoucherListInput) (count int, err error) {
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
