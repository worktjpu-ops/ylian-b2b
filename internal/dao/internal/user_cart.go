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

// UserCartDao is the data access object for table trade_user_cart.
type UserCartDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns UserCartColumns // columns contains all the column names of Table for convenient usage.
}

// UserCartColumns defines and stores column names for table trade_user_cart.
type UserCartColumns struct {
	CartId         string // 编号
	UserId         string // 买家编号
	StoreId        string // 店铺编号
	ChainId        string // 门店编号
	ProductId      string // 产品编号
	ItemId         string // 商品编号
	CartQuantity   string // 购买商品数量
	CartType       string // 购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销
	ActivityId     string // 活动Id-加价购等等加入购物的需要提示
	ActivityItemId string // 加入购物车所属活动Item编号
	CartSelect     string // 选中状态(BOOL):0-未选;1-已选
	CartTtl        string // 有效时间戳
	CartTime       string // 添加时间戳
	CartFile       string // 文件
	Version        string // 版本
	PrimaryKey     string // 主键
}

// userCartColumns holds the columns for table trade_user_cart.
var userCartColumns = UserCartColumns{
	CartId:         "cart_id",
	UserId:         "user_id",
	StoreId:        "store_id",
	ChainId:        "chain_id",
	ProductId:      "product_id",
	ItemId:         "item_id",
	CartQuantity:   "cart_quantity",
	CartType:       "cart_type",
	ActivityId:     "activity_id",
	ActivityItemId: "activity_item_id",
	CartSelect:     "cart_select",
	CartTtl:        "cart_ttl",
	CartTime:       "cart_time",
	CartFile:       "cart_file",
	Version:        "version",
	PrimaryKey:     "cart_id",
}

// NewUserCartDao creates and returns a new DAO object for table data access.
func NewUserCartDao() *UserCartDao {
	return &UserCartDao{
		group:   "trade",
		table:   "trade_user_cart",
		columns: userCartColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserCartDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserCartDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserCartDao) Columns() UserCartColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserCartDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserCartDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserCartDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *UserCartDao) Get(ctx context.Context, id any) (one *entity.UserCart, err error) {
	var entitys []*entity.UserCart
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
func (dao *UserCartDao) Gets(ctx context.Context, id any) (entitys []*entity.UserCart, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *UserCartDao) Find(ctx context.Context, in *do.UserCartListInput) (out []*entity.UserCart, err error) {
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
func (dao *UserCartDao) FindOne(ctx context.Context, in *do.UserCartListInput) (one *entity.UserCart, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.UserCart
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
func (dao *UserCartDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.UserCartListInput) (out gdb.Result, err error) {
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
func (dao *UserCartDao) FindKey(ctx context.Context, in *do.UserCartListInput) (out []interface{}, err error) {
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
func (dao *UserCartDao) List(ctx context.Context, in *do.UserCartListInput) (out *do.UserCartListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.UserCartListOutput{}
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
func (dao *UserCartDao) Add(ctx context.Context, in *do.UserCart) (lastInsertId int64, err error) {
	data := do.UserCart{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *UserCartDao) Edit(ctx context.Context, id any, in *do.UserCart) (int64, error) {
	data := do.UserCart{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *UserCartDao) EditWhere(ctx context.Context, where *do.UserCartListInput, in *do.UserCart) (int64, error) {
	data := do.UserCart{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *UserCartDao) Save(ctx context.Context, in *do.UserCart) (affected int64, err error) {
	if g.NewVar(in.CartId).IsEmpty() {
		in.CartId = nil
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *UserCartDao) Saves(ctx context.Context, in []*do.UserCart) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].CartId).IsEmpty() {
			in[i].CartId = nil
		}
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *UserCartDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *UserCartDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *UserCartDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *UserCartDao) RemoveWhere(ctx context.Context, where *do.UserCartListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *UserCartDao) Count(ctx context.Context, in *do.UserCartListInput) (count int, err error) {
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
