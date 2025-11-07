package dao

import (
	"context"
	"database/sql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"math"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility"
	"yinglianai.com/utility/core/ml"
)

// internalActivityBaseDao is internal type for wrapping internal DAO implements.
type internalActivityBaseDao = *internal.ActivityBaseDao

// activityBaseDao is the data access object for table marketing_activity_base.
// You can define custom methods on it to extend its functionality as you wish.
type activityBaseDao struct {
	internalActivityBaseDao
}

var (
	// ActivityBase is globally public accessible object for table marketing_activity_base operations.
	ActivityBase = activityBaseDao{
		internal.NewActivityBaseDao(),
	}
)

// Get 读取一条记录
func (dao *activityBaseDao) Get(ctx context.Context, id any) (one *entity.ActivityBase, err error) {
	var entitys []*entity.ActivityBase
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
func (dao *activityBaseDao) Gets(ctx context.Context, id any) (entitys []*entity.ActivityBase, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *activityBaseDao) Find(ctx context.Context, in *do.ActivityBaseListInput) (out []*entity.ActivityBase, err error) {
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
func (dao *activityBaseDao) FindOne(ctx context.Context, in *do.ActivityBaseListInput) (one *entity.ActivityBase, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ActivityBase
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
func (dao *activityBaseDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *do.ActivityBaseListInput) (out gdb.Result, err error) {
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
func (dao *activityBaseDao) FindKey(ctx context.Context, in *do.ActivityBaseListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().ActId, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().ActId].IsEmpty() {
			out = append(out, record[dao.Columns().ActId])
		}
	}

	return out, err
}

// FindKeyMap 查询主键数据
func (dao *activityBaseDao) FindKeyMap(ctx context.Context, field string, in *do.ActivityBaseListInput) (out []gdb.Value, err error) {
	idRes, err := dao.FindFields(ctx, field, in)

	if err != nil {
		return nil, err
	}

	out = make([]gdb.Value, 0)
	for _, record := range idRes {
		if !record[field].IsEmpty() {
			out = append(out, record[field])
		}
	}

	return out, err
}

// List 分页读取
func (dao *activityBaseDao) List(ctx context.Context, in *do.ActivityBaseListInput) (out *do.ActivityBaseListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &do.ActivityBaseListOutput{
		Items: make([]*entity.ActivityBase, 0),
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
func (dao *activityBaseDao) Add(ctx context.Context, in *do.ActivityBase) (lastInsertId int64, err error) {
	in.ActTypeId = utility.AnyToPgArray(in.ActTypeId)
	data := do.ActivityBase{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.Columns().ActId).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *activityBaseDao) Edit(ctx context.Context, id any, in *do.ActivityBase) (int64, error) {
	if !g.IsEmpty(in.ActTypeId) {
		in.ActTypeId = utility.AnyToPgArray(in.ActTypeId)
	}
	data := do.ActivityBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *activityBaseDao) EditWhere(ctx context.Context, where *do.ActivityBaseListInput, in *do.ActivityBase) (int64, error) {
	data := do.ActivityBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *activityBaseDao) Save(ctx context.Context, in *do.ActivityBase) (affected int64, err error) {
	if g.IsEmpty(in.ActId) {
		in.ActId = nil
	}
	if !g.IsEmpty(in.ActTypeId) {
		in.ActTypeId = utility.AnyToPgArray(in.ActTypeId)
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().ActId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *activityBaseDao) Saves(ctx context.Context, in []*do.ActivityBase) (affected int64, err error) {
	for i := range in {
		if g.IsEmpty(in[i].ActId) {
			in[i].ActId = nil
		}
		if !g.IsEmpty(in[i].ActTypeId) {
			in[i].ActTypeId = utility.AnyToPgArray(in[i].ActTypeId)
		}
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().ActId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *activityBaseDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *activityBaseDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *activityBaseDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *activityBaseDao) RemoveWhere(ctx context.Context, where *do.ActivityBaseListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *activityBaseDao) Count(ctx context.Context, in *do.ActivityBaseListInput) (count int, err error) {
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
