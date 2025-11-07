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

// ProductBrandDao is the data access object for table pt_product_brand.
type ProductBrandDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ProductBrandColumns // columns contains all the column names of Table for convenient usage.
}

// ProductBrandColumns defines and stores column names for table pt_product_brand.
type ProductBrandColumns struct {
	BrandId        string // 品牌编号
	BrandName      string // 品牌名称
	BrandCode      string // 品牌拼音
	BrandInitial   string // 首字母
	BrandDesc      string // 品牌描述
	CategoryId     string // 所属分类:一级分类即可
	BrandShowType  string // 展示方式(ENUM):1-图片; 2-文字  | 在“全部品牌”页面的展示方式，如果设置为“图片”则显示该品牌的“品牌图片标识”，如果设置为“文字”则显示该品牌的“品牌名”
	BrandImage     string // 品牌LOGO
	BrandRecommend string // 是否推荐(BOOL):1-是; 0-否
	BrandEnable    string // 是否启用(BOOL):1-启用; 0-禁用
	StoreId        string // 店铺编号
	BrandApply     string // 品牌申请(ENUM):0-申请中; 1-通过 | 申请功能是会员使用，系统后台默认为1
	BrandBg        string // 背景图
	BrandSort      string // 排序
	PrimaryKey     string // 主键
}

// productBrandColumns holds the columns for table pt_product_brand.
var productBrandColumns = ProductBrandColumns{
	BrandId:        "brand_id",
	BrandName:      "brand_name",
	BrandCode:      "brand_code",
	BrandInitial:   "brand_initial",
	BrandDesc:      "brand_desc",
	CategoryId:     "category_id",
	BrandShowType:  "brand_show_type",
	BrandImage:     "brand_image",
	BrandRecommend: "brand_recommend",
	BrandEnable:    "brand_enable",
	StoreId:        "store_id",
	BrandApply:     "brand_apply",
	BrandBg:        "brand_bg",
	BrandSort:      "brand_sort",
	PrimaryKey:     "brand_id",
}

// NewProductBrandDao creates and returns a new DAO object for table data access.
func NewProductBrandDao() *ProductBrandDao {
	return &ProductBrandDao{
		group:   "pt",
		table:   "pt_product_brand",
		columns: productBrandColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductBrandDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductBrandDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductBrandDao) Columns() ProductBrandColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductBrandDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductBrandDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductBrandDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ProductBrandDao) Get(ctx context.Context, id any) (one *entity.ProductBrand, err error) {
	var entitys []*entity.ProductBrand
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
func (dao *ProductBrandDao) Gets(ctx context.Context, id any) (entitys []*entity.ProductBrand, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ProductBrandDao) Find(ctx context.Context, in *do.ProductBrandListInput) (out []*entity.ProductBrand, err error) {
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
func (dao *ProductBrandDao) FindOne(ctx context.Context, in *do.ProductBrandListInput) (one *entity.ProductBrand, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ProductBrand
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
func (dao *ProductBrandDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ProductBrandListInput) (out gdb.Result, err error) {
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
func (dao *ProductBrandDao) FindKey(ctx context.Context, in *do.ProductBrandListInput) (out []interface{}, err error) {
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
func (dao *ProductBrandDao) List(ctx context.Context, in *do.ProductBrandListInput) (out *do.ProductBrandListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ProductBrandListOutput{
		Items: make([]*entity.ProductBrand, 0),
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
func (dao *ProductBrandDao) Add(ctx context.Context, in *do.ProductBrand) (lastInsertId int64, err error) {
	data := do.ProductBrand{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.columns.PrimaryKey).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ProductBrandDao) Edit(ctx context.Context, id any, in *do.ProductBrand) (int64, error) {
	data := do.ProductBrand{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ProductBrandDao) EditWhere(ctx context.Context, where *do.ProductBrandListInput, in *do.ProductBrand) (int64, error) {
	data := do.ProductBrand{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ProductBrandDao) Save(ctx context.Context, in *do.ProductBrand) (affected int64, err error) {
	if g.NewVar(in.BrandId).IsEmpty() {
		in.BrandId = nil
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *ProductBrandDao) Saves(ctx context.Context, in []*do.ProductBrand) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].BrandId).IsEmpty() {
			in[i].BrandId = nil
		}
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.columns.PrimaryKey).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *ProductBrandDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ProductBrandDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ProductBrandDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ProductBrandDao) RemoveWhere(ctx context.Context, where *do.ProductBrandListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ProductBrandDao) Count(ctx context.Context, in *do.ProductBrandListInput) (count int, err error) {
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
