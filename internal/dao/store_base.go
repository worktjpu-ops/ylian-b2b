package dao

import (
	"context"
	"database/sql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"math"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// internalStoreBaseDao is internal type for wrapping internal DAO implements.
type internalStoreBaseDao = *internal.StoreBaseDao

// storeBaseDao is the data access object for table shop_store_base.
// You can define custom methods on it to extend its functionality as you wish.
type storeBaseDao struct {
	internalStoreBaseDao
}

var (
	// StoreBase is globally public accessible object for table shop_store_base operations.
	StoreBase = storeBaseDao{
		internal.NewStoreBaseDao(),
	}
)

// Fill with you ideas below.

// Get 读取一条记录
func (dao *storeBaseDao) Get(ctx context.Context, id any) (one *entity.StoreBase, err error) {
	var entitys []*entity.StoreBase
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
func (dao *storeBaseDao) Gets(ctx context.Context, id any) (entitys []*entity.StoreBase, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *storeBaseDao) Find(ctx context.Context, in *model.StoreBaseListInput) (out []*entity.StoreBase, err error) {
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
func (dao *storeBaseDao) FindOne(ctx context.Context, in *model.StoreBaseListInput) (one *entity.StoreBase, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.StoreBase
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
func (dao *storeBaseDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *model.StoreBaseListInput) (out gdb.Result, err error) {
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
func (dao *storeBaseDao) FindKey(ctx context.Context, in *model.StoreBaseListInput) (out []interface{}, err error) {
	idRes, err := dao.FindFields(ctx, dao.Columns().StoreId, in)

	if err != nil {
		return nil, err
	}

	for _, record := range idRes {
		if !record[dao.Columns().StoreId].IsEmpty() {
			out = append(out, record[dao.Columns().StoreId])
		}
	}

	return out, err
}

// List 分页读取
func (dao *storeBaseDao) List(ctx context.Context, in *model.StoreBaseListInput) (out *model.StoreBaseListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.StoreBaseListOutput{
		Items: make([]*entity.StoreBase, 0),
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
func (dao *storeBaseDao) Add(ctx context.Context, in *do.StoreBase) (lastInsertId int64, err error) {
	data := do.StoreBase{}
	if err = gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	return dao.Ctx(ctx).Data(data).FieldsEx(dao.Columns().StoreId).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *storeBaseDao) Edit(ctx context.Context, id any, in *do.StoreBase) (int64, error) {
	data := do.StoreBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(data).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *storeBaseDao) EditWhere(ctx context.Context, where *model.StoreBaseListInput, in *do.StoreBase) (int64, error) {
	data := do.StoreBase{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *storeBaseDao) Save(ctx context.Context, in *do.StoreBase) (affected int64, err error) {
	if g.IsEmpty(in.StoreId) {
		in.StoreId = nil
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().StoreId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *storeBaseDao) Saves(ctx context.Context, in []*do.StoreBase) (affected int64, err error) {
	for i := range in {
		if g.IsEmpty(in[i].StoreId) {
			in[i].StoreId = nil
		}
	}

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().StoreId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *storeBaseDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *storeBaseDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *storeBaseDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// RemoveWhere 根据Where条件删除
func (dao *storeBaseDao) RemoveWhere(ctx context.Context, where *model.StoreBaseListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *storeBaseDao) Count(ctx context.Context, in *model.StoreBaseListInput) (count int, err error) {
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

// ListBuyerStore 查询买家店铺数据记录
func (dao *storeBaseDao) ListBuyerStore(ctx context.Context, in *model.StoreBaseListInput) (out *model.StoreBaseListOutput, err error) {
	sub := dao.DB().Model("shop_store_base sb").Safe().Ctx(ctx).
		InnerJoin("trade_order_item oi", "oi.buyer_store_id = sb.store_id ").
		Group("sb.store_id,oi.order_id").
		Fields("sb.store_id,oi.order_id")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out = &model.StoreBaseListOutput{
		Items: make([]*entity.StoreBase, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	sub2 := dao.DB().Model("? as A", sub).Safe().Ctx(ctx).Group("store_id")
	// 查询记录总数
	count, err1 := sub2.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub2 = sub2.Fields("store_id").
		Order("COUNT(1)"+" "+in.Sort).
		Page(in.Page, in.Size)

	// 对象转换
	if err := sub2.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// ListSellerStore 查询卖家店铺数据记录
func (dao *storeBaseDao) ListSellerStore(ctx context.Context, in *model.StoreBaseListInput) (out *model.StoreBaseListOutput, err error) {
	sub := dao.DB().Model("shop_store_base sb").Safe().Ctx(ctx).
		InnerJoin("trade_order_item oi", "oi.store_id = sb.store_id ").
		Group("sb.store_id,oi.order_id").
		Fields("sb.store_id,oi.order_id")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out = &model.StoreBaseListOutput{
		Items: make([]*entity.StoreBase, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	sub2 := dao.DB().Model("? as A", sub).Safe().Ctx(ctx).Group("store_id")
	// 查询记录总数
	count, err1 := sub2.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub2 = sub2.Fields("store_id").
		Order("COUNT(1)"+" "+in.Sort).
		Page(in.Page, in.Size)

	// 对象转换
	if err := sub2.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

//SELECT
//  sb.store_id store_id,
//  COUNT ( f_store_id ) favorite_num
//FROM
//  "shop_store_base" sb
//  LEFT JOIN "shop_store_favorites" sf ON ( sb.store_id = sf.f_store_id )
//WHERE
//  ( sb.create_time >= '2024-08-14 09:39:00' )
//  AND ( sb.create_time < '2024-08-25 09:39:00' )
//  AND ( sb.store_id IN ( 1001, 1004 ) )
//  AND ( "sb"."store_type" = 2 )
//  AND ( "sf"."store_type" = 1 )
//GROUP BY
//  "sb"."store_id"
//ORDER BY
//  "favorite_num" DESC
//  LIMIT 10 OFFSET 0

// ListAndStatByFavNum 查询店铺,根据关注的数量排序
func (dao *storeBaseDao) ListAndStatByFavNum(ctx context.Context, in *model.StoreBaseListInput) (out *model.SearchStoreListOutput, err error) {
	query := dao.DB().Model("shop_store_base sb").Safe().Ctx(ctx).
		LeftJoin(
			"shop_store_favorites sf", "sb.store_id = sf.f_store_id",
		).
		Group("sb.store_id").
		Fields("sb.store_id store_id,count(f_store_id) favorite_num")

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.SearchStoreListOutput{
		Items: make([]*model.SearchStoreVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	sub2 := dao.DB().Model("? as A", query).Safe().Ctx(ctx).Group("store_id")
	// 查询记录总数
	count, err1 := sub2.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	query = query.Order("favorite_num"+" "+in.Sort).
		Page(in.Page, in.Size)
	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

//SELECT
//  sb.store_id,
//  (array_agg(store_name))[1] AS store_name,
//  (array_agg(store_logo))[1] AS store_logo,
//  (array_agg(store_grade_id))[1] AS store_grade_id,
//  COUNT ( sf2.f_store_id ) favorite_num
//FROM
//  shop_store_favorites AS sf
//  INNER JOIN shop_store_base sb ON sb.store_id = sf.f_store_id
//  INNER JOIN shop_store_favorites sf2 ON sf.f_store_id = sf2.f_store_id
//WHERE
//  sf.store_id = 1002
//GROUP BY
// sb.store_id

// ListFavStoreAndStatByFavNum 查询我关注的店铺,根据关注的数量排序
func (dao *storeBaseDao) ListFavStoreAndStatByFavNum(ctx context.Context, in *model.StoreBaseListInput) (out *model.SearchStoreListOutput, err error) {
	query := dao.DB().Model("shop_store_favorites sf").Safe().Ctx(ctx).
		InnerJoin(
			"shop_store_base sb", "sb.store_id = sf.f_store_id",
		).
		InnerJoin(
			"shop_store_favorites sf2", "sf.f_store_id = sf2.f_store_id",
		).
		Group("sb.store_id")

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.SearchStoreListOutput{
		Items: make([]*model.SearchStoreVo, 0),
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

	query = query.
		Fields(
			"sb.store_id",
			"(array_agg(store_name))[1] AS store_name",
			"(array_agg(store_logo))[1] AS store_logo",
			"(array_agg(store_grade_id))[1] AS store_grade_id",
			"COUNT ( sf2.f_store_id ) favorite_num",
			" true as is_favorite",
		).Order("favorite_num"+" "+in.Sort).
		Page(in.Page, in.Size)
	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// StatNameNum 统计名称
func (dao *storeBaseDao) StatNameNum(ctx context.Context, in *model.StoreBaseListInput) (out []*model.StatNameNum, err error) {

	query := dao.Ctx(ctx).
		Group(dao.Columns().StoreName).
		Fields(dao.Columns().StoreName + " item_name, count(1) as hit_num").
		Order("hit_num desc").
		Limit(consts.TOP10)

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}
