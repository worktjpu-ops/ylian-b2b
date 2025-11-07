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

// MaterialBaseDao is the data access object for table sys_material_base.
type MaterialBaseDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns MaterialBaseColumns // columns contains all the column names of Table for convenient usage.
}

// MaterialBaseColumns defines and stores column names for table sys_material_base.
type MaterialBaseColumns struct {
	MaterialId       string // 素材编号
	MaterialNumber   string // 附件md5
	GalleryId        string // 分类编号
	StoreId          string // 店铺编号
	UserId           string // 用户编号
	SubsiteId        string // 所属分站:0-总站
	MaterialUrl      string // 文件URL
	MaterialSource   string // 素材来源
	MaterialSort     string // 素材排序
	MaterialPath     string // 素材path:本地存储
	MaterialType     string // 素材类型
	MaterialImageH   string // 素材高度
	MaterialImageW   string // 素材宽度
	MaterialSize     string // 素材大小
	MaterialMimeType string // 素材类型
	MaterialAlt      string // 素材alt
	MaterialName     string // 素材标题
	MaterialDesc     string // 素材描述
	MaterialDuration string // 素材时长:（音频/视频）
	MaterialTime     string // 素材日期
	PrimaryKey       string // 主键
}

// materialBaseColumns holds the columns for table sys_material_base.
var materialBaseColumns = MaterialBaseColumns{
	MaterialId:       "material_id",
	MaterialNumber:   "material_number",
	GalleryId:        "gallery_id",
	StoreId:          "store_id",
	UserId:           "user_id",
	SubsiteId:        "subsite_id",
	MaterialUrl:      "material_url",
	MaterialSource:   "material_source",
	MaterialSort:     "material_sort",
	MaterialPath:     "material_path",
	MaterialType:     "material_type",
	MaterialImageH:   "material_image_h",
	MaterialImageW:   "material_image_w",
	MaterialSize:     "material_size",
	MaterialMimeType: "material_mime_type",
	MaterialAlt:      "material_alt",
	MaterialName:     "material_name",
	MaterialDesc:     "material_desc",
	MaterialDuration: "material_duration",
	MaterialTime:     "material_time",
	PrimaryKey:       "material_id",
}

// NewMaterialBaseDao creates and returns a new DAO object for table data access.
func NewMaterialBaseDao() *MaterialBaseDao {
	return &MaterialBaseDao{
		group:   "sys",
		table:   "sys_material_base",
		columns: materialBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *MaterialBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *MaterialBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *MaterialBaseDao) Columns() MaterialBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *MaterialBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *MaterialBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *MaterialBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Get 读取一条记录
func (dao *MaterialBaseDao) Get(ctx context.Context, id any) (one *entity.MaterialBase, err error) {
	var entitys []*entity.MaterialBase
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
func (dao *MaterialBaseDao) Gets(ctx context.Context, id any) (entitys []*entity.MaterialBase, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *MaterialBaseDao) Find(ctx context.Context, in *do.MaterialBaseListInput) (out []*entity.MaterialBase, err error) {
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
func (dao *MaterialBaseDao) FindOne(ctx context.Context, in *do.MaterialBaseListInput) (one *entity.MaterialBase, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.MaterialBase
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
func (dao *MaterialBaseDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.MaterialBaseListInput) (out gdb.Result, err error) {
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
func (dao *MaterialBaseDao) FindKey(ctx context.Context, in *do.MaterialBaseListInput) (out []interface{}, err error) {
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
func (dao *MaterialBaseDao) List(ctx context.Context, in *do.MaterialBaseListInput) (out *do.MaterialBaseListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.MaterialBaseListOutput{}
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
func (dao *MaterialBaseDao) Add(ctx context.Context, in *do.MaterialBase) (lastInsertId int64, err error) {
	data := do.MaterialBase{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *MaterialBaseDao) Edit(ctx context.Context, id any, in *do.MaterialBase) (int64, error) {
	data := do.MaterialBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *MaterialBaseDao) EditWhere(ctx context.Context, where *do.MaterialBaseListInput, in *do.MaterialBase) (int64, error) {
	data := do.MaterialBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *MaterialBaseDao) Save(ctx context.Context, in *do.MaterialBase) (affected int64, err error) {
	data := do.MaterialBase{}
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
func (dao *MaterialBaseDao) Saves(ctx context.Context, in []*do.MaterialBase) (affected int64, err error) {
	data := []do.MaterialBase{}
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
func (dao *MaterialBaseDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *MaterialBaseDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *MaterialBaseDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *MaterialBaseDao) RemoveWhere(ctx context.Context, where *do.MaterialBaseListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *MaterialBaseDao) Count(ctx context.Context, in *do.MaterialBaseListInput) (count int, err error) {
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
