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

// ProductItemSeqDao is the data access object for table pt_product_item_seq.
type ProductItemSeqDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns ProductItemSeqColumns // columns contains all the column names of Table for convenient usage.
}

// ProductItemSeqColumns defines and stores column names for table pt_product_item_seq.
type ProductItemSeqColumns struct {
	ProductItemSeqId  string // 编号:md5product_item_seq_val
	ProductItemSeqVal string // 编号值
	ItemId            string // 商品编号-SKU编号
	ProductId         string // 产品编号
	PrimaryKey        string // 主键
}

// productItemSeqColumns holds the columns for table pt_product_item_seq.
var productItemSeqColumns = ProductItemSeqColumns{
	ProductItemSeqId:  "product_item_seq_id",
	ProductItemSeqVal: "product_item_seq_val",
	ItemId:            "item_id",
	ProductId:         "product_id",
	PrimaryKey:        "product_item_seq_id",
}

// NewProductItemSeqDao creates and returns a new DAO object for table data access.
func NewProductItemSeqDao() *ProductItemSeqDao {
	return &ProductItemSeqDao{
		group:   "pt",
		table:   "pt_product_item_seq",
		columns: productItemSeqColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductItemSeqDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductItemSeqDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductItemSeqDao) Columns() ProductItemSeqColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductItemSeqDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductItemSeqDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductItemSeqDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ProductItemSeqDao) Get(ctx context.Context, id any) (one *entity.ProductItemSeq, err error) {
	var entitys []*entity.ProductItemSeq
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
func (dao *ProductItemSeqDao) Gets(ctx context.Context, id any) (entitys []*entity.ProductItemSeq, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ProductItemSeqDao) Find(ctx context.Context, in *do.ProductItemSeqListInput) (out []*entity.ProductItemSeq, err error) {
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
func (dao *ProductItemSeqDao) FindOne(ctx context.Context, in *do.ProductItemSeqListInput) (one *entity.ProductItemSeq, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ProductItemSeq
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
func (dao *ProductItemSeqDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ProductItemSeqListInput) (out gdb.Result, err error) {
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
func (dao *ProductItemSeqDao) FindKey(ctx context.Context, in *do.ProductItemSeqListInput) (out []interface{}, err error) {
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
func (dao *ProductItemSeqDao) List(ctx context.Context, in *do.ProductItemSeqListInput) (out *do.ProductItemSeqListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ProductItemSeqListOutput{}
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
func (dao *ProductItemSeqDao) Add(ctx context.Context, in *do.ProductItemSeq) (lastInsertId int64, err error) {
	data := do.ProductItemSeq{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ProductItemSeqDao) Edit(ctx context.Context, id any, in *do.ProductItemSeq) (int64, error) {
	data := do.ProductItemSeq{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ProductItemSeqDao) EditWhere(ctx context.Context, where *do.ProductItemSeqListInput, in *do.ProductItemSeq) (int64, error) {
	data := do.ProductItemSeq{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ProductItemSeqDao) Save(ctx context.Context, in *do.ProductItemSeq) (affected int64, err error) {
	if g.NewVar(in.ProductItemSeqId).IsEmpty() {
		in.ProductItemSeqId = nil
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *ProductItemSeqDao) Saves(ctx context.Context, in []*do.ProductItemSeq) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].ProductItemSeqId).IsEmpty() {
			in[i].ProductItemSeqId = nil
		}
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *ProductItemSeqDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ProductItemSeqDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ProductItemSeqDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ProductItemSeqDao) RemoveWhere(ctx context.Context, where *do.ProductItemSeqListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ProductItemSeqDao) Count(ctx context.Context, in *do.ProductItemSeqListInput) (count int, err error) {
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
