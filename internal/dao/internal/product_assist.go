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

// ProductAssistDao is the data access object for table pt_product_assist.
type ProductAssistDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns ProductAssistColumns // columns contains all the column names of Table for convenient usage.
}

// ProductAssistColumns defines and stores column names for table pt_product_assist.
type ProductAssistColumns struct {
	AssistId       string // 辅助属性编号
	AssistName     string // 辅助属性名称
	TypeId         string // 所属类型编号
	CategoryId     string // 分类编号:只在后台快捷定位中起作用
	AssistItem     string // 辅助属性选项(DOT)
	AssistFormat   string // 显示类型(LIST):select-select;checkbox-checkbox;radio-radio;text-text;
	AssistIsSearch string // 是否被搜索(BOOL):0-不搜索; 1-搜索
	AssistSort     string // 辅助属性排序
	PrimaryKey     string // 主键
}

// productAssistColumns holds the columns for table pt_product_assist.
var productAssistColumns = ProductAssistColumns{
	AssistId:       "assist_id",
	AssistName:     "assist_name",
	TypeId:         "type_id",
	CategoryId:     "category_id",
	AssistItem:     "assist_item",
	AssistFormat:   "assist_format",
	AssistIsSearch: "assist_is_search",
	AssistSort:     "assist_sort",
	PrimaryKey:     "assist_id",
}

// NewProductAssistDao creates and returns a new DAO object for table data access.
func NewProductAssistDao() *ProductAssistDao {
	return &ProductAssistDao{
		group:   "pt",
		table:   "pt_product_assist",
		columns: productAssistColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductAssistDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductAssistDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductAssistDao) Columns() ProductAssistColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductAssistDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductAssistDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductAssistDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ProductAssistDao) Get(ctx context.Context, id any) (one *entity.ProductAssist, err error) {
	var entitys []*entity.ProductAssist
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
func (dao *ProductAssistDao) Gets(ctx context.Context, id any) (entitys []*entity.ProductAssist, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ProductAssistDao) Find(ctx context.Context, in *do.ProductAssistListInput) (out []*entity.ProductAssist, err error) {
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
func (dao *ProductAssistDao) FindOne(ctx context.Context, in *do.ProductAssistListInput) (one *entity.ProductAssist, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ProductAssist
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
func (dao *ProductAssistDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ProductAssistListInput) (out gdb.Result, err error) {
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
func (dao *ProductAssistDao) FindKey(ctx context.Context, in *do.ProductAssistListInput) (out []interface{}, err error) {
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
func (dao *ProductAssistDao) List(ctx context.Context, in *do.ProductAssistListInput) (out *do.ProductAssistListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ProductAssistListOutput{
		Items: make([]*entity.ProductAssist, 0),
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
func (dao *ProductAssistDao) Add(ctx context.Context, in *do.ProductAssist) (lastInsertId int64, err error) {
	data := do.ProductAssist{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ProductAssistDao) Edit(ctx context.Context, id any, in *do.ProductAssist) (int64, error) {
	data := do.ProductAssist{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ProductAssistDao) EditWhere(ctx context.Context, where *do.ProductAssistListInput, in *do.ProductAssist) (int64, error) {
	data := do.ProductAssist{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ProductAssistDao) Save(ctx context.Context, in *do.ProductAssist) (affected int64, err error) {
	if g.NewVar(in.AssistId).IsEmpty() {
		in.AssistId = nil
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *ProductAssistDao) Saves(ctx context.Context, in []*do.ProductAssist) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].AssistId).IsEmpty() {
			in[i].AssistId = nil
		}
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *ProductAssistDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ProductAssistDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ProductAssistDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ProductAssistDao) RemoveWhere(ctx context.Context, where *do.ProductAssistListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ProductAssistDao) Count(ctx context.Context, in *do.ProductAssistListInput) (count int, err error) {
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
