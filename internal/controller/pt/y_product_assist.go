package pt

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	YlProductAssist = cYlProductAssist{}
)

type cYlProductAssist struct{}

// ListAssist 属性分类列表
func (c *cYlProductAssist) ListAssist(ctx context.Context, req *pt.YlPtAssistListReq) (res *pt.YlPtAssistListRes, err error) {
	typeId := req.TypeId
	item := do.ProductAssist{TypeId: typeId}

	if typeId == 0 {
		item.AssistId = nil
	}

	var likes []*ml.WhereExt

	if req.AssistName != "" {
		likes = []*ml.WhereExt{{
			Column: dao.ProductAssist.Columns().AssistName,
			Val:    "%" + req.AssistName + "%",
		}}
	}

	var result, errSrv = service.ProductAssist().List(ctx, &do.ProductAssistListInput{
		BaseList: ml.BaseList{Page: req.Page,
			Size:      req.Size,
			WhereLike: likes,
			Sidx:      dao.ProductAssist.Columns().AssistSort,
			Sort:      "ASC"},
		Where: item,
	})

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistListRes{
		Items:   result.Items,
		Page:    result.Page,
		Records: result.Records,
		Total:   result.Total,
		Size:    result.Size,
	}

	return
}

func (c *cYlProductAssist) Tree(ctx context.Context, req *pt.YlPtAssistTreeReq) (res pt.YlPtAssistTreeRes, err error) {
	var result, errSrv = service.ProductAssist().Tree(ctx)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Struct(result, &res); err != nil {
		return nil, err
	}

	return
}

// AddAssist 添加属性分类
func (c *cYlProductAssist) AddAssist(ctx context.Context, req *pt.YlPtAssistAddReq) (res *pt.YlPtAssistEditRes, err error) {
	input := do.ProductAssist{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductAssist().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistEditRes{
		AssistId: uint64(result),
	}

	return
}

// EditAssist 编辑属性分类
func (c *cYlProductAssist) EditAssist(ctx context.Context, req *pt.YlPtAssistEditReq) (res *pt.YlPtAssistEditRes, err error) {
	input := do.ProductAssist{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	_, errSrv := service.ProductAssist().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistEditRes{
		AssistId: req.AssistId,
	}

	return
}

// 删除属性分类 删除属性分类
func (c *cYlProductAssist) RemoveAssist(ctx context.Context, req *pt.YlPtAssistRemoveReq) (res *pt.YlPtAssistRemoveRes, err error) {
	var _, errSrv = service.ProductAssist().Remove(ctx, req.AssistId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistRemoveRes{}

	return
}

//====================================================

// ListItem 属性项目列表
func (c *cYlProductAssist) ListItem(ctx context.Context, req *pt.YlPtAssistItemListReq) (res *pt.YlPtAssistItemListRes, err error) {
	assistId := req.AssistId
	item := do.ProductAssistItem{AssistId: assistId}

	if assistId == 0 {
		item.AssistItemId = nil
	}

	var likes []*ml.WhereExt

	if req.AssistItemName != "" {
		likes = []*ml.WhereExt{{
			Column: dao.ProductAssistItem.Columns().AssistItemName,
			Val:    "%" + req.AssistItemName + "%",
		}}
	}

	var result, errSrv = service.ProductAssistItem().List(ctx, &do.ProductAssistItemListInput{
		BaseList: ml.BaseList{Page: req.Page,
			Size:      req.Size,
			WhereLike: likes,
			Sidx:      dao.ProductAssistItem.Columns().AssistItemSort,
			Sort:      "ASC"},
		Where: item,
	})

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistItemListRes{
		Items:   result.Items,
		Page:    result.Page,
		Records: result.Records,
		Total:   result.Total,
		Size:    result.Size,
	}

	return
}

// AddItem 添加属性项目
func (c *cYlProductAssist) AddItem(ctx context.Context, req *pt.YlPtAssistItemAddReq) (res *pt.YlPtAssistItemEditRes, err error) {
	input := do.ProductAssistItem{}

	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductAssistItem().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistItemEditRes{
		AssistItemId: uint64(result),
	}

	return
}

// EditItem 编辑属性项目
func (c *cYlProductAssist) EditItem(ctx context.Context, req *pt.YlPtAssistItemEditReq) (res *pt.YlPtAssistItemEditRes, err error) {
	input := do.ProductAssistItem{}

	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var _, errSrv = service.ProductAssistItem().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistItemEditRes{
		AssistItemId: req.AssistItemId,
	}

	return
}

// RemoveItem 删除属性项目
func (c *cYlProductAssist) RemoveItem(ctx context.Context, req *pt.YlPtAssistItemRemoveReq) (res *pt.YlPtAssistItemRemoveRes, err error) {
	var _, errSrv = service.ProductAssistItem().Remove(ctx, req.AssistItemId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.YlPtAssistItemRemoveRes{}

	return
}
