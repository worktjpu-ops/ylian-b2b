package dao

import (
	"context"
	"database/sql"
	"math"

	"yinglianai.com/utility"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// internalProductCommentDao is internal type for wrapping internal DAO implements.
type internalProductCommentDao = *internal.ProductCommentDao

// productCommentDao is the data access object for table pt_product_comment.
// You can define custom methods on it to extend its functionality as you wish.
type productCommentDao struct {
	internalProductCommentDao
}

var (
	// ProductComment is globally public accessible object for table pt_product_comment operations.
	ProductComment = productCommentDao{
		internal.NewProductCommentDao(),
	}
)

// Get 读取一条记录
func (dao *productCommentDao) Get(ctx context.Context, id any) (one *entity.ProductComment, err error) {
	var entitys []*entity.ProductComment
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
func (dao *productCommentDao) Gets(ctx context.Context, id any) (entitys []*entity.ProductComment, err error) {
	if !g.IsEmpty(id) {
		err = dao.Ctx(ctx).WherePri(id).Scan(&entitys)
	}

	return entitys, err
}

// Find 查询数据
func (dao *productCommentDao) Find(ctx context.Context, in *model.ProductCommentListInput) (out []*entity.ProductComment, err error) {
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
func (dao *productCommentDao) FindOne(ctx context.Context, in *model.ProductCommentListInput) (one *entity.ProductComment, err error) {
	in.BaseList.Size = 1

	var entitys []*entity.ProductComment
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
func (dao *productCommentDao) FindFields(ctx context.Context, fieldNamesOrMapStruct interface{}, in *model.ProductCommentListInput) (out gdb.Result, err error) {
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
func (dao *productCommentDao) FindKey(ctx context.Context, in *model.ProductCommentListInput) (out []interface{}, err error) {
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

// FindKeyMap 查询主键数据
func (dao *productCommentDao) FindKeyMap(ctx context.Context, field string, in *model.ProductCommentListInput) (out []gdb.Value, err error) {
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
func (dao *productCommentDao) List(ctx context.Context, in *model.ProductCommentListInput) (out *model.ProductCommentListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.ProductCommentListOutput{
		Items: make([]*entity.ProductComment, 0),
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
func (dao *productCommentDao) Add(ctx context.Context, in *do.ProductComment) (lastInsertId int64, err error) {
	in.CommentTags = utility.AnyToPgArray(in.CommentTags)

	return dao.Ctx(ctx).Data(in).FieldsEx(dao.Columns().CommentId).OmitNil().InsertAndGetId()
}

// Edit 编辑
func (dao *productCommentDao) Edit(ctx context.Context, id any, in *do.ProductComment) (int64, error) {
	in.CommentTags = utility.AnyToPgArray(in.CommentTags)

	//FieldsEx(dao.Columns().Id)
	return dao.Ctx(ctx).Data(in).OmitNil().WherePri(id).UpdateAndGetAffected()
}

// EditWhere 根据Where条件编辑
func (dao *productCommentDao) EditWhere(ctx context.Context, where *model.ProductCommentListInput, in *do.ProductComment) (int64, error) {
	data := do.ProductComment{}
	if err := gconv.Scan(in, &data); err != nil {
		return 0, err
	}

	query := dao.Ctx(ctx).Data(data).OmitNil().Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	return query.UpdateAndGetAffected()
}

// Save 保存
func (dao *productCommentDao) Save(ctx context.Context, in *do.ProductComment) (affected int64, err error) {
	if g.NewVar(in.CommentId).IsEmpty() {
		in.CommentId = nil
	}
	in.CommentTags = utility.AnyToPgArray(in.CommentTags)

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().CommentId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *productCommentDao) Saves(ctx context.Context, in []*do.ProductComment) (affected int64, err error) {
	for i := range in {
		if g.NewVar(in[i].CommentId).IsEmpty() {
			in[i].CommentId = nil
		}
		in[i].CommentTags = utility.AnyToPgArray(in[i].CommentTags)
	}
	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().CommentId).OmitNil().Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Increment 增加
func (dao *productCommentDao) Increment(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Increment(column, amount)
}

// Decrement 减少
func (dao *productCommentDao) Decrement(ctx context.Context, id any, column string, amount interface{}) (sql.Result, error) {
	return dao.Ctx(ctx).WherePri(id).Decrement(column, amount)
}

// Remove 根据主键删除
func (dao *productCommentDao) Remove(ctx context.Context, id any) (int64, error) {
	res, err := dao.Ctx(ctx).WherePri(id).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Remove 根据Where条件删除
func (dao *productCommentDao) RemoveWhere(ctx context.Context, where *model.ProductCommentListInput) (int64, error) {
	query := dao.Ctx(ctx).Where(where.Where)
	query = ml.BuildWhere(query, where.WhereLike, where.WhereExt)

	res, err := query.Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Count 查询数据记录
func (dao *productCommentDao) Count(ctx context.Context, in *model.ProductCommentListInput) (count int, err error) {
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

// StatNumByItem 根据商品统计评论数量
func (dao *productCommentDao) StatNumByItem(ctx context.Context, in *model.ProductCommentListInput) ([]*model.StatNumByItem, error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)
	query = query.Group("item_id").Fields("item_id, count(1) as num")

	out := make([]*model.StatNumByItem, 0)
	if err := query.Scan(&out); err != nil {
		return out, err
	}
	return out, nil
}
