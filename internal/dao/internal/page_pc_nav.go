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

// PagePcNavDao is the data access object for table sys_page_pc_nav.
type PagePcNavDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns PagePcNavColumns // columns contains all the column names of Table for convenient usage.
}

// PagePcNavColumns defines and stores column names for table sys_page_pc_nav.
type PagePcNavColumns struct {
	NavId           string // 导航编号
	NavType         string // 类别(ENUM):0-自定义导航;1-商品分类;2-文章导航;3-活动导航
	NavItemId       string // 类别内容编号
	NavTitle        string // 导航标题
	NavUrl          string // 导航链接(HTML)
	NavPosition     string // 导航位置(ENUM):0-头部;1-中部;2-底部
	NavTargetBlank  string // 是否以新窗口打开(BOOL):1-是; 0-否
	NavImage        string // 导航图片
	NavDropdownMenu string // 导航下拉内容(HTML)
	NavOrder        string // 排序
	NavEnable       string // 是否启用(BOOL):1-是; 0-否
	NavBuildin      string // 系统内置(ENUM):1-是; 0-否
	PrimaryKey      string // 主键
}

// pagePcNavColumns holds the columns for table sys_page_pc_nav.
var pagePcNavColumns = PagePcNavColumns{
	NavId:           "nav_id",
	NavType:         "nav_type",
	NavItemId:       "nav_item_id",
	NavTitle:        "nav_title",
	NavUrl:          "nav_url",
	NavPosition:     "nav_position",
	NavTargetBlank:  "nav_target_blank",
	NavImage:        "nav_image",
	NavDropdownMenu: "nav_dropdown_menu",
	NavOrder:        "nav_order",
	NavEnable:       "nav_enable",
	NavBuildin:      "nav_buildin",
	PrimaryKey:      "nav_id",
}

// NewPagePcNavDao creates and returns a new DAO object for table data access.
func NewPagePcNavDao() *PagePcNavDao {
	return &PagePcNavDao{
		group:   "sys",
		table:   "sys_page_pc_nav",
		columns: pagePcNavColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *PagePcNavDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *PagePcNavDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *PagePcNavDao) Columns() PagePcNavColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *PagePcNavDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *PagePcNavDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *PagePcNavDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *PagePcNavDao) Get(ctx context.Context, id any) (one *entity.PagePcNav, err error) {
	var entitys []*entity.PagePcNav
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
func (dao *PagePcNavDao) Gets(ctx context.Context, id any) (entitys []*entity.PagePcNav, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *PagePcNavDao) Find(ctx context.Context, in *do.PagePcNavListInput) (out []*entity.PagePcNav, err error) {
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
func (dao *PagePcNavDao) FindOne(ctx context.Context, in *do.PagePcNavListInput) (one *entity.PagePcNav, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.PagePcNav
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
func (dao *PagePcNavDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.PagePcNavListInput) (out gdb.Result, err error) {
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
func (dao *PagePcNavDao) FindKey(ctx context.Context, in *do.PagePcNavListInput) (out []interface{}, err error) {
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
func (dao *PagePcNavDao) List(ctx context.Context, in *do.PagePcNavListInput) (out *do.PagePcNavListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.PagePcNavListOutput{}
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
func (dao *PagePcNavDao) Add(ctx context.Context, in *do.PagePcNav) (lastInsertId int64, err error) {
	data := do.PagePcNav{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *PagePcNavDao) Edit(ctx context.Context, id any, in *do.PagePcNav) (int64, error) {
	data := do.PagePcNav{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *PagePcNavDao) EditWhere(ctx context.Context, where *do.PagePcNavListInput, in *do.PagePcNav) (int64, error) {
	data := do.PagePcNav{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *PagePcNavDao) Save(ctx context.Context, in *do.PagePcNav) (affected int64, err error) {
	data := do.PagePcNav{}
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
func (dao *PagePcNavDao) Saves(ctx context.Context, in []*do.PagePcNav) (affected int64, err error) {
	data := []do.PagePcNav{}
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
func (dao *PagePcNavDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *PagePcNavDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *PagePcNavDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *PagePcNavDao) RemoveWhere(ctx context.Context, where *do.PagePcNavListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *PagePcNavDao) Count(ctx context.Context, in *do.PagePcNavListInput) (count int, err error) {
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
