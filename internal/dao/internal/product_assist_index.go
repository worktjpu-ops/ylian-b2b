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

// ProductAssistIndexDao is the data access object for table pt_product_assist_index.
type ProductAssistIndexDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns ProductAssistIndexColumns // columns contains all the column names of Table for convenient usage.
}

// ProductAssistIndexColumns defines and stores column names for table pt_product_assist_index.
type ProductAssistIndexColumns struct {
	ProductAssistIndexId string // product_id-assist_id
	ProductId            string // 商品公共表编号
	AssistId             string // 属性编号
	AssistItemId         string // 属性值(DOT)
	PrimaryKey           string // 主键
}

// productAssistIndexColumns holds the columns for table pt_product_assist_index.
var productAssistIndexColumns = ProductAssistIndexColumns{
	ProductAssistIndexId: "product_assist_index_id",
	ProductId:            "product_id",
	AssistId:             "assist_id",
	AssistItemId:         "assist_item_id",
	PrimaryKey:           "product_assist_index_id",
}

// NewProductAssistIndexDao creates and returns a new DAO object for table data access.
func NewProductAssistIndexDao() *ProductAssistIndexDao {
	return &ProductAssistIndexDao{
		group:   "pt",
		table:   "pt_product_assist_index",
		columns: productAssistIndexColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductAssistIndexDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductAssistIndexDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductAssistIndexDao) Columns() ProductAssistIndexColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductAssistIndexDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductAssistIndexDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductAssistIndexDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ProductAssistIndexDao) Get(ctx context.Context, id any) (one *entity.ProductAssistIndex, err error) {
	var entitys []*entity.ProductAssistIndex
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
func (dao *ProductAssistIndexDao) Gets(ctx context.Context, id any) (entitys []*entity.ProductAssistIndex, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ProductAssistIndexDao) Find(ctx context.Context, in *do.ProductAssistIndexListInput) (out []*entity.ProductAssistIndex, err error) {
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
func (dao *ProductAssistIndexDao) FindOne(ctx context.Context, in *do.ProductAssistIndexListInput) (one *entity.ProductAssistIndex, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ProductAssistIndex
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
func (dao *ProductAssistIndexDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ProductAssistIndexListInput) (out gdb.Result, err error) {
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
func (dao *ProductAssistIndexDao) FindKey(ctx context.Context, in *do.ProductAssistIndexListInput) (out []interface{}, err error) {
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
func (dao *ProductAssistIndexDao) List(ctx context.Context, in *do.ProductAssistIndexListInput) (out *do.ProductAssistIndexListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ProductAssistIndexListOutput{
		Items: make([]*entity.ProductAssistIndex, 0),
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
func (dao *ProductAssistIndexDao) Add(ctx context.Context, in *do.ProductAssistIndex) (lastInsertId int64, err error) {
	data := do.ProductAssistIndex{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ProductAssistIndexDao) Edit(ctx context.Context, id any, in *do.ProductAssistIndex) (int64, error) {
	data := do.ProductAssistIndex{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ProductAssistIndexDao) EditWhere(ctx context.Context, where *do.ProductAssistIndexListInput, in *do.ProductAssistIndex) (int64, error) {
	data := do.ProductAssistIndex{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ProductAssistIndexDao) Save(ctx context.Context, in *do.ProductAssistIndex) (affected int64, err error) {
	if g.NewVar(in.ProductAssistIndexId).IsEmpty() {
		in.ProductAssistIndexId = nil
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *ProductAssistIndexDao) Saves(ctx context.Context, in []*do.ProductAssistIndex) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].ProductAssistIndexId).IsEmpty() {
			in[i].ProductAssistIndexId = nil
		}
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *ProductAssistIndexDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ProductAssistIndexDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ProductAssistIndexDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ProductAssistIndexDao) RemoveWhere(ctx context.Context, where *do.ProductAssistIndexListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ProductAssistIndexDao) Count(ctx context.Context, in *do.ProductAssistIndexListInput) (count int, err error) {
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
