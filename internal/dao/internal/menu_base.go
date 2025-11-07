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

// MenuBaseDao is the data access object for table admin_menu_base.
type MenuBaseDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns MenuBaseColumns // columns contains all the column names of Table for convenient usage.
}

// MenuBaseColumns defines and stores column names for table admin_menu_base.
type MenuBaseColumns struct {
	MenuId         string // 菜单编号
	MenuParentId   string // 菜单父编号
	MenuTitle      string // 菜单名称
	MenuUrl        string // 页面网址
	MenuName       string // 组件名称
	MenuPath       string // 组件路由
	MenuComponent  string // 组件路径
	MenuRedirect   string // 重定向
	MenuClose      string // 允许关闭(BOOL):0-禁止;1-允许
	MenuHidden     string // 是否隐藏(BOOL):0-展示;1-隐藏
	MenuEnable     string // 是否启用(BOOL):0-禁用;1-启用
	MenuClass      string // 样式class
	MenuIcon       string // 图标设置
	MenuDot        string // 是否红点(BOOL):0-隐藏;1-显示
	MenuBubble     string // 菜单标签
	MenuSort       string // 菜单排序
	MenuType       string // 菜单类型(LIST):0-按钮;1-菜单
	MenuNote       string // 备注
	MenuFunc       string // 功能开启:设置config_key
	MenuRole       string // 角色类型(LIST):1-平台;2-商户;3-门店
	MenuParam      string // url参数
	MenuPermission string // 权限标识:后端地址
	MenuBuildin    string // 系统内置(BOOL):1-是; 0-否
	MenuTime       string // 最后更新时间
	PrimaryKey     string // 主键
}

// menuBaseColumns holds the columns for table admin_menu_base.
var menuBaseColumns = MenuBaseColumns{
	MenuId:         "menu_id",
	MenuParentId:   "menu_parent_id",
	MenuTitle:      "menu_title",
	MenuUrl:        "menu_url",
	MenuName:       "menu_name",
	MenuPath:       "menu_path",
	MenuComponent:  "menu_component",
	MenuRedirect:   "menu_redirect",
	MenuClose:      "menu_close",
	MenuHidden:     "menu_hidden",
	MenuEnable:     "menu_enable",
	MenuClass:      "menu_class",
	MenuIcon:       "menu_icon",
	MenuDot:        "menu_dot",
	MenuBubble:     "menu_bubble",
	MenuSort:       "menu_sort",
	MenuType:       "menu_type",
	MenuNote:       "menu_note",
	MenuFunc:       "menu_func",
	MenuRole:       "menu_role",
	MenuParam:      "menu_param",
	MenuPermission: "menu_permission",
	MenuBuildin:    "menu_buildin",
	MenuTime:       "menu_time",
	PrimaryKey:     "menu_id",
}

// NewMenuBaseDao creates and returns a new DAO object for table data access.
func NewMenuBaseDao() *MenuBaseDao {
	return &MenuBaseDao{
		group:   "admin",
		table:   "admin_menu_base2",
		columns: menuBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *MenuBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *MenuBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *MenuBaseDao) Columns() MenuBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *MenuBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *MenuBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *MenuBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *MenuBaseDao) Get(ctx context.Context, id any) (one *entity.MenuBase, err error) {
	var entitys []*entity.MenuBase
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
func (dao *MenuBaseDao) Gets(ctx context.Context, id any) (entitys []*entity.MenuBase, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *MenuBaseDao) Find(ctx context.Context, in *do.MenuBaseListInput) (out []*entity.MenuBase, err error) {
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
func (dao *MenuBaseDao) FindOne(ctx context.Context, in *do.MenuBaseListInput) (one *entity.MenuBase, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.MenuBase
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
func (dao *MenuBaseDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.MenuBaseListInput) (out gdb.Result, err error) {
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
func (dao *MenuBaseDao) FindKey(ctx context.Context, in *do.MenuBaseListInput) (out []interface{}, err error) {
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
func (dao *MenuBaseDao) List(ctx context.Context, in *do.MenuBaseListInput) (out *do.MenuBaseListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.MenuBaseListOutput{}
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
func (dao *MenuBaseDao) Add(ctx context.Context, in *do.MenuBase) (lastInsertId int64, err error) {
	data := do.MenuBase{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *MenuBaseDao) Edit(ctx context.Context, id any, in *do.MenuBase) (int64, error) {
	data := do.MenuBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *MenuBaseDao) EditWhere(ctx context.Context, where *do.MenuBaseListInput, in *do.MenuBase) (int64, error) {
	data := do.MenuBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *MenuBaseDao) Save(ctx context.Context, in *do.MenuBase) (affected int64, err error) {
	data := do.MenuBase{}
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
func (dao *MenuBaseDao) Saves(ctx context.Context, in []*do.MenuBase) (affected int64, err error) {
	data := []do.MenuBase{}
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
func (dao *MenuBaseDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *MenuBaseDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *MenuBaseDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *MenuBaseDao) RemoveWhere(ctx context.Context, where *do.MenuBaseListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *MenuBaseDao) Count(ctx context.Context, in *do.MenuBaseListInput) (count int, err error) {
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
