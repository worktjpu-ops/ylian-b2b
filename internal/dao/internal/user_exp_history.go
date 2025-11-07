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

// UserExpHistoryDao is the data access object for table pay_user_exp_history.
type UserExpHistoryDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns UserExpHistoryColumns // columns contains all the column names of Table for convenient usage.
}

// UserExpHistoryColumns defines and stores column names for table pay_user_exp_history.
type UserExpHistoryColumns struct {
	ExpLogId    string //
	ExpKindId   string // 类型(ENUM):1-获取;2-消耗
	ExpTypeId   string // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId      string // 会员编号
	ExpLogValue string // 可用经验
	UserExp     string // 当前经验
	ExpLogTime  string // 创建时间
	ExpLogDesc  string // 描述
	StoreId     string // 所属店铺
	ExpLogDate  string // 获得经验的日期
	PrimaryKey  string // 主键
}

// userExpHistoryColumns holds the columns for table pay_user_exp_history.
var userExpHistoryColumns = UserExpHistoryColumns{
	ExpLogId:    "exp_log_id",
	ExpKindId:   "exp_kind_id",
	ExpTypeId:   "exp_type_id",
	UserId:      "user_id",
	ExpLogValue: "exp_log_value",
	UserExp:     "user_exp",
	ExpLogTime:  "exp_log_time",
	ExpLogDesc:  "exp_log_desc",
	StoreId:     "store_id",
	ExpLogDate:  "exp_log_date",
	PrimaryKey:  "exp_log_id",
}

// NewUserExpHistoryDao creates and returns a new DAO object for table data access.
func NewUserExpHistoryDao() *UserExpHistoryDao {
	return &UserExpHistoryDao{
		group:   "pay",
		table:   "pay_user_exp_history",
		columns: userExpHistoryColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserExpHistoryDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserExpHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserExpHistoryDao) Columns() UserExpHistoryColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserExpHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserExpHistoryDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserExpHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *UserExpHistoryDao) Get(ctx context.Context, id any) (one *entity.UserExpHistory, err error) {
	var entitys []*entity.UserExpHistory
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
func (dao *UserExpHistoryDao) Gets(ctx context.Context, id any) (entitys []*entity.UserExpHistory, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *UserExpHistoryDao) Find(ctx context.Context, in *do.UserExpHistoryListInput) (out []*entity.UserExpHistory, err error) {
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
func (dao *UserExpHistoryDao) FindOne(ctx context.Context, in *do.UserExpHistoryListInput) (one *entity.UserExpHistory, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.UserExpHistory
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
func (dao *UserExpHistoryDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.UserExpHistoryListInput) (out gdb.Result, err error) {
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
func (dao *UserExpHistoryDao) FindKey(ctx context.Context, in *do.UserExpHistoryListInput) (out []interface{}, err error) {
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
func (dao *UserExpHistoryDao) List(ctx context.Context, in *do.UserExpHistoryListInput) (out *do.UserExpHistoryListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.UserExpHistoryListOutput{}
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
func (dao *UserExpHistoryDao) Add(ctx context.Context, in *do.UserExpHistory) (lastInsertId int64, err error) {
	data := do.UserExpHistory{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *UserExpHistoryDao) Edit(ctx context.Context, id any, in *do.UserExpHistory) (int64, error) {
	data := do.UserExpHistory{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *UserExpHistoryDao) EditWhere(ctx context.Context, where *do.UserExpHistoryListInput, in *do.UserExpHistory) (int64, error) {
	data := do.UserExpHistory{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *UserExpHistoryDao) Save(ctx context.Context, in *do.UserExpHistory) (affected int64, err error) {
	if g.IsEmpty(in.ExpLogId) {
		in.ExpLogId = nil
	}

	res, err := dao.Ctx(ctx).Data(in).OmitNil().OnConflict(dao.Columns().ExpLogId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *UserExpHistoryDao) Saves(ctx context.Context, in []*do.UserExpHistory) (affected int64, err error) {
	for i := range in {
		if g.IsEmpty(in[i].ExpLogId) {
			in[i].ExpLogId = nil
		}
	}
	res, err := dao.Ctx(ctx).Data(in).OmitNil().OnConflict(dao.Columns().ExpLogId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *UserExpHistoryDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *UserExpHistoryDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *UserExpHistoryDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *UserExpHistoryDao) RemoveWhere(ctx context.Context, where *do.UserExpHistoryListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *UserExpHistoryDao) Count(ctx context.Context, in *do.UserExpHistoryListInput) (count int, err error) {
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
