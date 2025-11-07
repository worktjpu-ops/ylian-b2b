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

// StoreExpressLogisticsDao is the data access object for table shop_store_express_logistics.
type StoreExpressLogisticsDao struct {
	table   string                       // table is the underlying table name of the DAO.
	group   string                       // group is the database configuration group name of current DAO.
	columns StoreExpressLogisticsColumns // columns contains all the column names of Table for convenient usage.
}

// StoreExpressLogisticsColumns defines and stores column names for table shop_store_express_logistics.
type StoreExpressLogisticsColumns struct {
	LogisticsId        string // 出货单编号
	StoreId            string // 店铺编号
	ChainId            string // 门店编号
	LogisticsName      string // 物流名称
	LogisticsPinyin    string // 物流拼音
	LogisticsNumber    string // 公司编号
	LogisticsState     string // 面单状态(BOOL):1-启用;0-禁用
	ExpressId          string // 快递编号
	ExpressName        string // 快递名称
	LogisticsIsDefault string // 是否为默认(BOOL):1-默认;0-非默认
	LogisticsIntl      string // 国家编码
	LogisticsMobile    string // 联系手机
	LogisticsContacter string // 联系人
	LogisticsAddress   string // 联系地址
	LogisticsFee       string // 物流运费
	LogisticsIsEnable  string // 是否启用(BOOL):1-启用;0-禁用
	CreateTime         string // 创建时间
	PrimaryKey         string // 主键
}

// storeExpressLogisticsColumns holds the columns for table shop_store_express_logistics.
var storeExpressLogisticsColumns = StoreExpressLogisticsColumns{
	LogisticsId:        "logistics_id",
	StoreId:            "store_id",
	ChainId:            "chain_id",
	LogisticsName:      "logistics_name",
	LogisticsPinyin:    "logistics_pinyin",
	LogisticsNumber:    "logistics_number",
	LogisticsState:     "logistics_state",
	ExpressId:          "express_id",
	ExpressName:        "express_name",
	LogisticsIsDefault: "logistics_is_default",
	LogisticsIntl:      "logistics_intl",
	LogisticsMobile:    "logistics_mobile",
	LogisticsContacter: "logistics_contacter",
	LogisticsAddress:   "logistics_address",
	LogisticsFee:       "logistics_fee",
	LogisticsIsEnable:  "logistics_is_enable",
	CreateTime:         "create_time",
	PrimaryKey:         "logistics_id",
}

// NewStoreExpressLogisticsDao creates and returns a new DAO object for table data access.
func NewStoreExpressLogisticsDao() *StoreExpressLogisticsDao {
	return &StoreExpressLogisticsDao{
		group:   "shop",
		table:   "shop_store_express_logistics",
		columns: storeExpressLogisticsColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreExpressLogisticsDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreExpressLogisticsDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreExpressLogisticsDao) Columns() StoreExpressLogisticsColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreExpressLogisticsDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreExpressLogisticsDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreExpressLogisticsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *StoreExpressLogisticsDao) Get(ctx context.Context, id any) (one *entity.StoreExpressLogistics, err error) {
	var entitys []*entity.StoreExpressLogistics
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
func (dao *StoreExpressLogisticsDao) Gets(ctx context.Context, id any) (entitys []*entity.StoreExpressLogistics, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *StoreExpressLogisticsDao) Find(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out []*entity.StoreExpressLogistics, err error) {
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
func (dao *StoreExpressLogisticsDao) FindOne(ctx context.Context, in *do.StoreExpressLogisticsListInput) (one *entity.StoreExpressLogistics, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.StoreExpressLogistics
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
func (dao *StoreExpressLogisticsDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.StoreExpressLogisticsListInput) (out gdb.Result, err error) {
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
func (dao *StoreExpressLogisticsDao) FindKey(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out []interface{}, err error) {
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
func (dao *StoreExpressLogisticsDao) List(ctx context.Context, in *do.StoreExpressLogisticsListInput) (out *do.StoreExpressLogisticsListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.StoreExpressLogisticsListOutput{
		Items: make([]*entity.StoreExpressLogistics, 0),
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
func (dao *StoreExpressLogisticsDao) Add(ctx context.Context, in *do.StoreExpressLogistics) (lastInsertId int64, err error) {
	data := do.StoreExpressLogistics{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *StoreExpressLogisticsDao) Edit(ctx context.Context, id any, in *do.StoreExpressLogistics) (int64, error) {
	data := do.StoreExpressLogistics{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *StoreExpressLogisticsDao) EditWhere(ctx context.Context, where *do.StoreExpressLogisticsListInput, in *do.StoreExpressLogistics) (int64, error) {
	data := do.StoreExpressLogistics{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *StoreExpressLogisticsDao) Save(ctx context.Context, in *do.StoreExpressLogistics) (affected int64, err error) {
	if g.NewVar(in.LogisticsId).IsEmpty() {
		in.LogisticsId = nil
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *StoreExpressLogisticsDao) Saves(ctx context.Context, in []*do.StoreExpressLogistics) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].LogisticsId).IsEmpty() {
			in[i].LogisticsId = nil
		}
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *StoreExpressLogisticsDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *StoreExpressLogisticsDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *StoreExpressLogisticsDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *StoreExpressLogisticsDao) RemoveWhere(ctx context.Context, where *do.StoreExpressLogisticsListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *StoreExpressLogisticsDao) Count(ctx context.Context, in *do.StoreExpressLogisticsListInput) (count int, err error) {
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
