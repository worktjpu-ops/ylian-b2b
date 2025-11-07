package product

import (
	"context"

	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type sProductAssist struct{}

func init() {
	service.RegisterProductAssist(NewAssist())
}

func NewAssist() *sProductAssist {
	return &sProductAssist{}
}

// Get 读取属性
func (s *sProductAssist) Get(ctx context.Context, id any) (out *entity.ProductAssist, err error) {
	var list []*entity.ProductAssist
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条属性
func (s *sProductAssist) Gets(ctx context.Context, id any) (list []*entity.ProductAssist, err error) {
	err = dao.ProductAssist.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductAssist) Find(ctx context.Context, in *do.ProductAssistListInput) (out []*entity.ProductAssist, err error) {
	out, err = dao.ProductAssist.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductAssist) List(ctx context.Context, in *do.ProductAssistListInput) (out *do.ProductAssistListOutput, err error) {
	out, err = dao.ProductAssist.List(ctx, in)

	return out, err
}

// Tree 查询数据
func (s *sProductAssist) Tree(ctx context.Context) (out []*model.ProductAssistTreeVo, err error) {
	// 获取配置列表
	var productAssistList, error = service.ProductAssist().Find(ctx, &do.ProductAssistListInput{
		BaseList: ml.BaseList{
			Sidx: dao.ProductAssist.Columns().AssistId,
			Sort: "ASC"},
	})

	if error != nil {
		err = error
	}

	//过滤分类编号
	categoryList := array.Column(productAssistList, dao.ProductAssist.Columns().CategoryId)

	var productCategory, errorType = service.ProductCategory().Gets(ctx, categoryList)

	if errorType != nil {
		err = errorType
	}

	out = make([]*model.ProductAssistTreeVo, 0)
	for _, v := range productCategory {
		categoryId := v.CategoryId
		it := &model.ProductAssistTreeVo{}
		it.AssistId = v.CategoryId
		it.AssistName = v.CategoryName

		// 查询配置项列表
		itemList := make([]*entity.ProductAssist, 0)
		for _, v := range productAssistList {
			if categoryId == v.CategoryId {
				itemList = append(itemList, v)
			}
		}

		if len(itemList) > 0 {
			it.Children = itemList
			// 加入数组
			out = append(out, it)
		}
	}

	return out, err
}

// Add 新增
func (s *sProductAssist) Add(ctx context.Context, in *do.ProductAssist) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductAssist.Add(ctx, in)
	if err != nil {
		return 0, err
	}

	_, err = service.ProductType().UpdateAssistIds(ctx, in.TypeId)
	if err != nil {
		return 0, err
	}

	return lastInsertId, err
}

// Edit 编辑
func (s *sProductAssist) Edit(ctx context.Context, in *do.ProductAssist) (affected int64, err error) {
	affected, err = dao.ProductAssist.Edit(ctx, in.AssistId, in)

	if err != nil {
		return 0, err
	}

	return
}

// Remove 删除多条记录模式
func (s *sProductAssist) Remove(ctx context.Context, id any) (affected int64, err error) {
	one, err := dao.ProductAssist.Get(ctx, id)

	//todo 是否可以删除判断

	affected, err = dao.ProductAssist.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	_, err = service.ProductType().UpdateAssistIds(ctx, one.TypeId)
	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetAssists 获取商品辅助属性
func (s *sProductAssist) GetAssists(ctx context.Context, assistIds string) (out []*model.ProductAssistOutput, err error) {
	out = make([]*model.ProductAssistOutput, 0)

	if assistIds == "" {
		return
	}

	assistIdList := gconv.Strings(gstr.Split(assistIds, ","))

	if len(assistIdList) == 0 {
		return
	}

	assistList, err := dao.ProductAssist.Find(ctx, &do.ProductAssistListInput{Where: do.ProductAssist{
		AssistId: assistIdList,
	}})

	assistItemList, err := dao.ProductAssistItem.Find(ctx, &do.ProductAssistItemListInput{Where: do.ProductAssistItem{
		AssistId: assistIdList,
	}})

	for _, assist := range assistList {
		assistOutPut := &model.ProductAssistOutput{}
		gconv.Struct(assist, assistOutPut)

		out = append(out, assistOutPut)

		assistItems := make([]*entity.ProductAssistItem, 0)
		for _, assistItem := range assistItemList {
			if assistOutPut.AssistId == assistItem.AssistId {
				assistItems = append(assistItems, assistItem)
			}
		}

		assistOutPut.Items = assistItems
	}

	return out, err
}
