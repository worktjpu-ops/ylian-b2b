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

// PageUserFormDao is the data access object for table sys_page_user_form.
type PageUserFormDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns PageUserFormColumns // columns contains all the column names of Table for convenient usage.
}

// PageUserFormColumns defines and stores column names for table sys_page_user_form.
type PageUserFormColumns struct {
	UserFormId       string // 页面编号
	PageId           string // 所属店铺
	UserId           string // 所属用户
	UserNickname     string // 用户昵称
	UserFormData     string // 提交数据
	FormQuestionData string // 表单数据
	UserFormTime     string // 提交时间
	StoreId          string // 商家编号
	PrimaryKey       string // 主键
}

// pageUserFormColumns holds the columns for table sys_page_user_form.
var pageUserFormColumns = PageUserFormColumns{
	UserFormId:       "user_form_id",
	PageId:           "page_id",
	UserId:           "user_id",
	UserNickname:     "user_nickname",
	UserFormData:     "user_form_data",
	FormQuestionData: "form_question_data",
	UserFormTime:     "user_form_time",
	StoreId:          "store_id",
	PrimaryKey:       "user_form_id",
}

// NewPageUserFormDao creates and returns a new DAO object for table data access.
func NewPageUserFormDao() *PageUserFormDao {
	return &PageUserFormDao{
		group:   "sys",
		table:   "sys_page_user_form",
		columns: pageUserFormColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *PageUserFormDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *PageUserFormDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *PageUserFormDao) Columns() PageUserFormColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *PageUserFormDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *PageUserFormDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *PageUserFormDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *PageUserFormDao) Get(ctx context.Context, id any) (one *entity.PageUserForm, err error) {
	var entitys []*entity.PageUserForm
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
func (dao *PageUserFormDao) Gets(ctx context.Context, id any) (entitys []*entity.PageUserForm, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *PageUserFormDao) Find(ctx context.Context, in *do.PageUserFormListInput) (out []*entity.PageUserForm, err error) {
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
func (dao *PageUserFormDao) FindOne(ctx context.Context, in *do.PageUserFormListInput) (one *entity.PageUserForm, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.PageUserForm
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
func (dao *PageUserFormDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.PageUserFormListInput) (out gdb.Result, err error) {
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
func (dao *PageUserFormDao) FindKey(ctx context.Context, in *do.PageUserFormListInput) (out []interface{}, err error) {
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
func (dao *PageUserFormDao) List(ctx context.Context, in *do.PageUserFormListInput) (out *do.PageUserFormListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.PageUserFormListOutput{}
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
func (dao *PageUserFormDao) Add(ctx context.Context, in *do.PageUserForm) (lastInsertId int64, err error) {
	data := do.PageUserForm{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *PageUserFormDao) Edit(ctx context.Context, id any, in *do.PageUserForm) (int64, error) {
	data := do.PageUserForm{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *PageUserFormDao) EditWhere(ctx context.Context, where *do.PageUserFormListInput, in *do.PageUserForm) (int64, error) {
	data := do.PageUserForm{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *PageUserFormDao) Save(ctx context.Context, in *do.PageUserForm) (affected int64, err error) {
	data := do.PageUserForm{}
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
func (dao *PageUserFormDao) Saves(ctx context.Context, in []*do.PageUserForm) (affected int64, err error) {
	data := []do.PageUserForm{}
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
func (dao *PageUserFormDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *PageUserFormDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *PageUserFormDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *PageUserFormDao) RemoveWhere(ctx context.Context, where *do.PageUserFormListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *PageUserFormDao) Count(ctx context.Context, in *do.PageUserFormListInput) (count int, err error) {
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
