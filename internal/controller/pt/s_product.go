package pt

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerProduct = cSellerProduct{}
)

type cSellerProduct struct{}

func (c *cSellerProduct) AddProduct(ctx context.Context, req *pt.SellerProductAddReq) (res *pt.SellerProductSaveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	//初始化请求默认值
	input := model.AddProductParams{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.ProductInventoryLock = consts.PT_INVENTORY_ORDER_LOCK
	var result, errSrv = service.SellerProduct().AddProduct(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerProductSaveRes{
		ProductId: result,
	}

	return
}

func (c *cSellerProduct) EditProduct(ctx context.Context, req *pt.SellerProductEditReq) (res *pt.SellerProductSaveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	//初始化请求默认值
	//初始化请求默认值
	input := model.AddProductParams{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.ProductInventoryLock = consts.PT_INVENTORY_ORDER_LOCK
	var result, errSrv = service.SellerProduct().EditProduct(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerProductSaveRes{
		ProductId: result,
	}

	return
}

// SpuList 商品列表
func (c *cSellerProduct) SpuList(ctx context.Context, req *pt.SellerSpuListReq) (res *pt.SellerSpuListRes, err error) {
	input := model.SellerSpuListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.SellerProduct().GetSpuList(ctx, &input)

	if errSrv != nil {
		err = errSrv
	}

	res = (*pt.SellerSpuListRes)(result)

	return
}
func (c *cSellerProduct) ExportList(ctx context.Context, req *pt.SellerSpuExportReq) (res *pt.SellerSpuExportRes, err error) {
	input := model.SellerSpuListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var errSrv = service.SellerProduct().ExportSpuList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerSpuExportRes{}, nil
}

// SpuDetail 商品信息
func (c *cSellerProduct) SpuDetail(ctx context.Context, req *pt.SellerSpuDetailReq) (res *pt.SellerSpuDetailRes, err error) {

	data, errSrv := service.SellerProduct().GetSpuDetail(ctx, service.BizCtx().GetStoreId(ctx), req.ProductId)
	if errSrv != nil {
		return nil, errSrv
	}
	if errScan := gconv.Scan(data, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

// SkuList 商品列表
func (c *cSellerProduct) SkuList(ctx context.Context, req *pt.SellerSkuListReq) (res *pt.SellerSkuListRes, err error) {
	input := model.SellerSkuListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.SellerProduct().GetSkuList(ctx, &input)

	if errSrv != nil {
		err = errSrv
	}

	res = (*pt.SellerSkuListRes)(result)

	return
}

// SkuDetail 商品信息
func (c *cSellerProduct) SkuDetail(ctx context.Context, req *pt.SellerSkuDetailReq) (res *pt.SellerSkuDetailRes, err error) {
	if err := c.check(ctx, []uint64{req.ItemId}); err != nil {
		return nil, err
	}

	data, errSrv := service.SellerProduct().GetSkuDetail(ctx, service.BizCtx().GetStoreId(ctx), req.ItemId)
	if errSrv != nil {
		return nil, errSrv
	}
	if errScan := gconv.Scan(data, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

func (c *cSellerProduct) SkuEditState(ctx context.Context, req *pt.SellerSkuEditStateReq) (res *pt.SellerSkuEditStateRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	errSrv := service.SellerProduct().EditSkuState(ctx, service.BizCtx().GetStoreId(ctx), req.ItemId, req.ProductStateId)

	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerSkuEditStateRes{}, nil
}

// EditSpuState 批量修改商品状态
func (c *cSellerProduct) EditSpuState(ctx context.Context, req *pt.SellerSpuEditStateReq) (res *pt.SellerSpuEditStateRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	errSrv := service.SellerProduct().EditSpuState(ctx, service.BizCtx().GetStoreId(ctx), req.ProductIds, req.ProductStateId)
	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerSpuEditStateRes{}, nil
}

// EditStock 批量修改商品状态
func (c *cSellerProduct) EditStock(ctx context.Context, req *pt.SellerSkuEditStockReq) (res *pt.SellerSkuEditStockRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, []uint64{req.ItemId}); err != nil {
		return nil, err
	}
	input := &model.ProductEditStockInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.BillTypeId = consts.BillTypeIn
	input.StockTransportTypeId = consts.StockInOther

	errSrv := service.SellerProduct().EditStock(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerSkuEditStockRes{}, nil
}

func (c *cSellerProduct) check(ctx context.Context, itemIds []uint64) error {
	item, errGets := service.ProductItem().Gets(ctx, itemIds)
	if errGets != nil {
		return errGets
	}
	if len(item) == 0 {
		return gerror.New("商品不存在")
	}
	if len(item) != len(itemIds) {
		return gerror.New("商品不存在")
	}
	for i := range item {
		if item[i].StoreId != service.BizCtx().GetStoreId(ctx) {
			return gerror.New("商品不存在")
		}
	}
	return nil
}

// DownloadTpl 下载模板
func (c *cSellerProduct) DownloadTpl(ctx context.Context, req *pt.SellerPtTplReq) (res *pt.SellerPtTplRes, err error) {

	errSrv := service.SellerProduct().DownloadTpl(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	return &pt.SellerPtTplRes{}, nil
}

func (c *cSellerProduct) DownloadErrReport(ctx context.Context, req *pt.SellerPtImportErrReportReq) (res *pt.SellerPtTplRes, err error) {
	errSrv := service.SellerProduct().DownloadErrReport(ctx, req.FileName)
	if errSrv != nil {
		return nil, errSrv
	}
	return &pt.SellerPtTplRes{}, nil
}

// ImportCustomer 分享码生成
func (c *cSellerProduct) ImportCustomer(ctx context.Context, req *pt.SellerPtImportExcelReq) (res *pt.SellerPtImportExcelRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	result, errSrv := service.SellerProduct().ImportSpu(ctx)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*pt.SellerPtImportExcelRes)(result)
	return res, nil
}

// AddSpuSpec 添加商品规格名称
func (c *cSellerProduct) AddSpuSpec(ctx context.Context, req *pt.SellerProductSkuAddReq) (res *pt.SellerPtTplRes, err error) {
	input := model.SpuSpecAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.SellerProduct().AddSpuSpec(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtTplRes{}, nil
}

// EditSpecName 修改商品规格名称
func (c *cSellerProduct) EditSpecName(ctx context.Context, req *pt.SellerSpuSpecEditReq) (res *pt.SellerPtTplRes, err error) {
	input := model.SpuSpecEditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.SellerProduct().EditSpec(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	return &pt.SellerPtTplRes{}, nil
}

// EditUnitName 修改商品单位名称接口
func (c *cSellerProduct) EditUnitName(ctx context.Context, req *pt.SellerSpuUnitEditReq) (res *pt.SellerPtTplRes, err error) {
	input := model.SpuUnitEditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	errSrv := service.SellerProduct().EditUnitName(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	return &pt.SellerPtTplRes{}, nil
}
