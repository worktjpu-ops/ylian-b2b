package pt

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerProductSpec = cSellerProductSpec{}
)

type cSellerProductSpec struct{}

// =================== 管理端使用 =========================

// Tree 站点设置
func (c *cSellerProductSpec) Tree(ctx context.Context, req *pt.SellerPtSpecTreeReq) (res []pt.SellerPtSpecTreeVoRes, err error) {
	// 获取配置列表
	var specData, errSrv = service.ProductSpec().Find(ctx, &do.ProductSpecListInput{
		BaseList: ml.BaseList{
			Sidx: dao.ProductSpec.Columns().SpecId,
			Sort: "ASC"},
	})

	if errSrv != nil {
		return nil, errSrv
	}

	//过滤分类编号
	/*
		var categorSellerist []uint

		for _, v := range specData {
			categoryId := v.CategoryId
			// 加入数组
			categorSellerist = append(categorSellerist, categoryId)
		}
	*/

	//categorSellerist := utility.ColumnAny[*entity.ProductSpec, uint](specData, "CategoryId")
	categorSellerist := array.Column(specData, "CategoryId")

	var productCategory, errorType = service.ProductCategory().Gets(ctx, categorSellerist)
	if errorType != nil {
		err = errorType
	}

	for _, v := range productCategory {
		//categoryId := v.CategoryId
		it := pt.SellerPtSpecTreeVoRes{}
		it.SpecId = v.CategoryId
		it.SpecName = v.CategoryName

		itemList := make([]map[string]interface{}, 0)
		for _, v := range specData {
			//if categoryId == v.CategoryId {

			items := make(map[string]interface{})
			items["spec_id"] = v.SpecId
			items["spec_name"] = v.SpecName

			itemList = append(itemList, items)
			//}
		}
		it.Children = itemList
		res = append(res, it)
	}
	return
}

func (c *cSellerProductSpec) List(ctx context.Context, req *pt.SellerPtSpecListReq) (res *pt.SellerPtSpecListRes, err error) {
	input := model.SellerPtSpecInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductSpec().GetListForSeller(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*pt.SellerPtSpecListRes)(result)

	return
}

// Add 新增菜单
func (c *cSellerProductSpec) Add(ctx context.Context, req *pt.SellerPtSpecAddReq) (res *pt.SellerPtSpecEditRes, err error) {
	input := do.ProductSpec{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductSpec().Add(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtSpecEditRes{
		SpecId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cSellerProductSpec) Edit(ctx context.Context, req *pt.SellerPtSpecEditReq) (res *pt.SellerPtSpecEditRes, err error) {
	input := do.ProductSpec{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.ProductSpec().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtSpecEditRes{
		SpecId: result,
	}

	return
}

// Remove 删除菜单
func (c *cSellerProductSpec) Remove(ctx context.Context, req *pt.SellerPtSpecRemoveReq) (res *pt.SellerPtSpecRemoveRes, err error) {

	var _, errSrv = service.ProductSpec().Remove(ctx, req.SpecId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtSpecRemoveRes{}

	return
}
