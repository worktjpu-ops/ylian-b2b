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

// ContractTypeDao is the data access object for table sys_contract_type.
type ContractTypeDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ContractTypeColumns // columns contains all the column names of Table for convenient usage.
}

// ContractTypeColumns defines and stores column names for table sys_contract_type.
type ContractTypeColumns struct {
	ContractTypeId      string // 保障编号
	ContractTypeName    string // 保障名称
	ContractTypeDesc    string // 保障简写
	ContractTypeText    string // 保障描述
	ContractTypeDeposit string // 保证金
	ContractTypeIcon    string // 项目图标
	ContractTypeUrl     string // 说明网址
	ContractTypeOrder   string // 保障排序
	ContractTypeEnable  string // 是否开启(BOOL):0-关闭;1-开启
	ContractTypeBuildin string // 系统内置(BOOL): 0-非内置;1-系统内置
	PrimaryKey          string // 主键
}

// contractTypeColumns holds the columns for table sys_contract_type.
var contractTypeColumns = ContractTypeColumns{
	ContractTypeId:      "contract_type_id",
	ContractTypeName:    "contract_type_name",
	ContractTypeDesc:    "contract_type_desc",
	ContractTypeText:    "contract_type_text",
	ContractTypeDeposit: "contract_type_deposit",
	ContractTypeIcon:    "contract_type_icon",
	ContractTypeUrl:     "contract_type_url",
	ContractTypeOrder:   "contract_type_order",
	ContractTypeEnable:  "contract_type_enable",
	ContractTypeBuildin: "contract_type_buildin",
	PrimaryKey:          "contract_type_id",
}

// NewContractTypeDao creates and returns a new DAO object for table data access.
func NewContractTypeDao() *ContractTypeDao {
	return &ContractTypeDao{
		group:   "sys",
		table:   "sys_contract_type",
		columns: contractTypeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ContractTypeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ContractTypeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ContractTypeDao) Columns() ContractTypeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ContractTypeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ContractTypeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ContractTypeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *ContractTypeDao) Get(ctx context.Context, id any) (one *entity.ContractType, err error) {
	var entitys []*entity.ContractType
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
func (dao *ContractTypeDao) Gets(ctx context.Context, id any) (entitys []*entity.ContractType, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *ContractTypeDao) Find(ctx context.Context, in *do.ContractTypeListInput) (out []*entity.ContractType, err error) {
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
func (dao *ContractTypeDao) FindOne(ctx context.Context, in *do.ContractTypeListInput) (one *entity.ContractType, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ContractType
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
func (dao *ContractTypeDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ContractTypeListInput) (out gdb.Result, err error) {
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
func (dao *ContractTypeDao) FindKey(ctx context.Context, in *do.ContractTypeListInput) (out []interface{}, err error) {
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
func (dao *ContractTypeDao) List(ctx context.Context, in *do.ContractTypeListInput) (out *do.ContractTypeListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ContractTypeListOutput{}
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
func (dao *ContractTypeDao) Add(ctx context.Context, in *do.ContractType) (lastInsertId int64, err error) {
	data := do.ContractType{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *ContractTypeDao) Edit(ctx context.Context, id any, in *do.ContractType) (int64, error) {
	data := do.ContractType{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *ContractTypeDao) EditWhere(ctx context.Context, where *do.ContractTypeListInput, in *do.ContractType) (int64, error) {
	data := do.ContractType{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *ContractTypeDao) Save(ctx context.Context, in *do.ContractType) (affected int64, err error) {
	data := do.ContractType{}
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
func (dao *ContractTypeDao) Saves(ctx context.Context, in []*do.ContractType) (affected int64, err error) {
	data := []do.ContractType{}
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
func (dao *ContractTypeDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *ContractTypeDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *ContractTypeDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *ContractTypeDao) RemoveWhere(ctx context.Context, where *do.ContractTypeListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *ContractTypeDao) Count(ctx context.Context, in *do.ContractTypeListInput) (count int, err error) {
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
