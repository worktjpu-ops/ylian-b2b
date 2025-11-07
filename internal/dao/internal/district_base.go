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

// DistrictBaseDao is the data access object for table sys_district_base.
type DistrictBaseDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns DistrictBaseColumns // columns contains all the column names of Table for convenient usage.
}

// DistrictBaseColumns defines and stores column names for table sys_district_base.
type DistrictBaseColumns struct {
	DistrictId       string // 地区编号
	DistrictName     string // 地区名称
	DistrictParentId string // 上级编号
	DistrictLevel    string // 地区等级
	DistrictCitycode string // 区号
	DistrictZipcode  string // 邮编
	DistrictLng      string // 经度
	DistrictLat      string // 维度
	DistrictSort     string // 地区排序
	PrimaryKey       string // 主键
}

// districtBaseColumns holds the columns for table sys_district_base.
var districtBaseColumns = DistrictBaseColumns{
	DistrictId:       "district_id",
	DistrictName:     "district_name",
	DistrictParentId: "district_parent_id",
	DistrictLevel:    "district_level",
	DistrictCitycode: "district_citycode",
	DistrictZipcode:  "district_zipcode",
	DistrictLng:      "district_lng",
	DistrictLat:      "district_lat",
	DistrictSort:     "district_sort",
	PrimaryKey:       "district_id",
}

// NewDistrictBaseDao creates and returns a new DAO object for table data access.
func NewDistrictBaseDao() *DistrictBaseDao {
	return &DistrictBaseDao{
		group:   "sys",
		table:   "sys_district_base",
		columns: districtBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *DistrictBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *DistrictBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *DistrictBaseDao) Columns() DistrictBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *DistrictBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *DistrictBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *DistrictBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *DistrictBaseDao) Get(ctx context.Context, id any) (one *entity.DistrictBase, err error) {
	var entitys []*entity.DistrictBase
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
func (dao *DistrictBaseDao) Gets(ctx context.Context, id any) (entitys []*entity.DistrictBase, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *DistrictBaseDao) Find(ctx context.Context, in *do.DistrictBaseListInput) (out []*entity.DistrictBase, err error) {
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
func (dao *DistrictBaseDao) FindOne(ctx context.Context, in *do.DistrictBaseListInput) (one *entity.DistrictBase, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.DistrictBase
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
func (dao *DistrictBaseDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.DistrictBaseListInput) (out gdb.Result, err error) {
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
func (dao *DistrictBaseDao) FindKey(ctx context.Context, in *do.DistrictBaseListInput) (out []interface{}, err error) {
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
func (dao *DistrictBaseDao) List(ctx context.Context, in *do.DistrictBaseListInput) (out *do.DistrictBaseListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.DistrictBaseListOutput{}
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
func (dao *DistrictBaseDao) Add(ctx context.Context, in *do.DistrictBase) (lastInsertId int64, err error) {
	data := do.DistrictBase{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *DistrictBaseDao) Edit(ctx context.Context, id any, in *do.DistrictBase) (int64, error) {
	data := do.DistrictBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *DistrictBaseDao) EditWhere(ctx context.Context, where *do.DistrictBaseListInput, in *do.DistrictBase) (int64, error) {
	data := do.DistrictBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *DistrictBaseDao) Save(ctx context.Context, in *do.DistrictBase) (affected int64, err error) {
	data := do.DistrictBase{}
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
func (dao *DistrictBaseDao) Saves(ctx context.Context, in []*do.DistrictBase) (affected int64, err error) {
	data := []do.DistrictBase{}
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
func (dao *DistrictBaseDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *DistrictBaseDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *DistrictBaseDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *DistrictBaseDao) RemoveWhere(ctx context.Context, where *do.DistrictBaseListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *DistrictBaseDao) Count(ctx context.Context, in *do.DistrictBaseListInput) (count int, err error) {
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
