package user

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserProductBrowse struct{}

func init() {
	service.RegisterUserProductBrowse(NewUserProductBrowse())
}

func NewUserProductBrowse() *sUserProductBrowse {
	return &sUserProductBrowse{}
}

// Find 查询数据
func (s *sUserProductBrowse) Find(ctx context.Context, in *do.UserProductBrowseListInput) (out []*entity.UserProductBrowse, err error) {
	out, err = dao.UserProductBrowse.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserProductBrowse) List(ctx context.Context, in *do.UserProductBrowseListInput) (out *do.UserProductBrowseListOutput, err error) {
	out, err = dao.UserProductBrowse.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserProductBrowse) Add(ctx context.Context, in *do.UserProductBrowse) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserProductBrowse.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserProductBrowse) Edit(ctx context.Context, in *do.UserProductBrowse) (affected int64, err error) {
	_, err = dao.UserProductBrowse.Edit(ctx, in.ProductBrowseId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserProductBrowse) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserProductBrowse.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetList 获取用户浏览商品列表
func (s *sUserProductBrowse) GetList(ctx context.Context, in *model.UserProductBrowseListInput) (*model.BuyerProductBrowseListOutput, error) {
	query := &do.UserProductBrowseListInput{
		BaseList: in.BaseList,
	}

	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.UserProductBrowse.Columns().BrowseTime,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.UserProductBrowse.Columns().BrowseTime,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if in.BrowseUserId != 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.UserProductBrowse.Columns().BrowseUserId,
			Val:    in.BrowseUserId,
			Symbol: ml.EQ,
		})
	}

	res, errList := s.List(ctx, query)
	if errList != nil {
		return nil, errList
	}
	out := &model.BuyerProductBrowseListOutput{
		Items:   make([]*model.BuyerProductBrowseVo, 0),
		Page:    res.Page,
		Total:   res.Total,
		Records: res.Records,
		Size:    res.Size,
	}

	if len(res.Items) == 0 {
		return out, nil
	}
	itemIds := make([]uint64, 0)
	for i := range res.Items {
		itemIds = append(itemIds, uint64(res.Items[i].ItemId))
	}

	return out, nil
}
