package stock

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerStocktaking = cSellerStocktaking{}
)

type cSellerStocktaking struct{}

func (c *cSellerStocktaking) List(ctx context.Context, req *stock.SellerStocktakingReq) (res *stock.SellerStocktakingRes, err error) {
	in := &model.StocktakingListInput{
		BaseList: ml.BaseList{
			Sidx: "created_at",
			Sort: "desc",
		},
		Where: &do.StocktakingBase{
			StoreId: service.BizCtx().GetStoreId(ctx),
		},
	}
	err = gconv.Scan(req, &in)

	if err != nil {
		return nil, err
	}
	out, err := service.Stocktaking().List(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStocktakingRes)(out)
	return res, err
}

func (c *cSellerStocktaking) Detail(ctx context.Context, req *stock.SellerStocktakingDetailReq) (res *stock.SellerStocktakingDetailRes, err error) {
	in := &model.StocktakingDetailInput{
		//BaseList: ml.BaseList{Sidx: "item_id"},
		Where: &do.StocktakingItem{
			StoreId: service.BizCtx().GetStoreId(ctx),
			AuditId: req.AuditId,
		},
	}
	err = gconv.Scan(req, &in)

	if err != nil {
		return nil, err
	}

	out, err := service.Stocktaking().Detail(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStocktakingDetailRes)(out)
	return res, err
}

func (c *cSellerStocktaking) Add(ctx context.Context, req *stock.SellerStocktakingAddReq) (res *stock.SellerStocktakingAddRes, err error) {
	in := &model.StocktakingAddInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
		UserId:  service.BizCtx().GetUserId(ctx),
	}
	err = gconv.Scan(req, &in)

	if err != nil {
		return nil, err
	}

	out, err := service.Stocktaking().Add(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStocktakingAddRes)(out)
	return res, err
}

func (c *cSellerStocktaking) Audit(ctx context.Context, req *stock.SellerStocktakingAuditReq) (res *stock.SellerStocktakingAuditRes, err error) {
	in := &model.StocktakingAuditInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
		UserId:  service.BizCtx().GetUserId(ctx),
	}
	err = gconv.Scan(req, &in)

	if err != nil {
		return nil, err
	}

	out, err := service.Stocktaking().Audit(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStocktakingAuditRes)(out)
	return res, err
}

func (c *cSellerStocktaking) Base(ctx context.Context, req *stock.SellerStocktakingBaseReq) (res *stock.SellerStocktakingBaseRes, err error) {
	in := &model.StocktakingBaseInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	err = gconv.Scan(req, &in)

	if err != nil {
		return nil, err
	}

	out, err := service.Stocktaking().Base(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStocktakingBaseRes)(out)
	return res, err
}

func (c *cSellerStocktaking) Export(ctx context.Context, req *stock.SellerStocktakingExportReq) (res *stock.SellerStocktakingExportRes, err error) {
	in := &model.StocktakingExportInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	err = gconv.Scan(req, &in)

	if err != nil {
		return nil, err
	}

	r := g.RequestFromCtx(ctx)

	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"stocktaking_record.xlsx")
	errSrv := service.Stocktaking().Export(ctx, r.Response.BufferWriter, in)
	if errSrv != nil {
		r.Response.ClearBuffer()
		return nil, gerror.Newf("生成模板失败:%+v", err)
	}
	r.Exit()
	return nil, nil
}

// Import 导入
func (c *cSellerStocktaking) Import(ctx context.Context, req *stock.SellerStocktakingImportReq) (res *stock.SellerStocktakingImportRes, err error) {
	err = c.checkFile(req.File, []string{"xlsx"}, 1024*1024*10)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActImport, consts.LogObjStock, "导入盘点失败")
			return
		}
		desc := fmt.Sprintf("导入盘点: %s", res.AuditId)
		_ = service.LogAction().Success(ctx, consts.LogActImport, consts.LogObjStock, desc, res.AuditId)
	}()
	result, err := service.Stocktaking().Import(ctx, &model.StocktakingImportInput{File: req.File})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerStocktakingImportRes)(result), nil
}

func (c *cSellerStocktaking) checkFile(file *ghttp.UploadFile, ext []string, size int64) error {
	extName := gfile.ExtName(file.Filename)
	isValid := false
	for _, v := range ext {
		if gstr.Equal(strings.ToLower(extName), v) {
			isValid = true
			break
		}
	}
	if !isValid {
		return gerror.New("文件格式不合法,只支持" + gstr.Join(ext, ",") + "格式")
	}
	if file.Size >= size {
		return gerror.New("文件大小不能超过10M")
	}
	return nil
}

// DownloadTplEmpty 下载模板（空白盘点模板）
func (c *cSellerStocktaking) DownloadTplEmpty(ctx context.Context, _ *stock.SellerStocktakingTplEmptyReq) (res *stock.SellerStocktakingTplRes, err error) {
	r := g.RequestFromCtx(ctx)

	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"stocktaking_empty_tpl.xlsx")
	errSrv := service.Stocktaking().DownloadTplEmpty(ctx, r.Response.BufferWriter)
	if errSrv != nil {
		r.Response.ClearBuffer()
		return nil, gerror.Newf("生成模板失败:%+v", err)
	}
	r.Exit()
	return nil, nil
}

// DownloadTplProduct 下载模板（商品盘点模板）
func (c *cSellerStocktaking) DownloadTplProduct(ctx context.Context, in *stock.SellerStocktakingTplProductReq) (res *stock.SellerStocktakingTplRes, err error) {
	input := &model.StocktakingTplProductInput{}
	errScan := gconv.Scan(in, &input)
	if errScan != nil {
		return nil, errScan
	}

	r := g.RequestFromCtx(ctx)

	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"stocktaking_product_tpl.xlsx")
	errSrv := service.Stocktaking().DownloadTplProduct(ctx, r.Response.BufferWriter, input)
	if errSrv != nil {
		r.Response.ClearBuffer()
		return nil, gerror.Newf("生成模板失败:%+v", err)
	}
	r.Exit()
	return nil, nil
}

// DownloadTplWarehouse 下载模板（仓库盘点模板）
func (c *cSellerStocktaking) DownloadTplWarehouse(ctx context.Context, in *stock.SellerStocktakingTplWarehouseReq) (res *stock.SellerStocktakingTplRes, err error) {
	r := g.RequestFromCtx(ctx)

	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"stocktaking_warehouse_tpl.xlsx")
	errSrv := service.Stocktaking().DownloadTplWarehouse(ctx, r.Response.BufferWriter, in.WarehouseId)
	if errSrv != nil {
		r.Response.ClearBuffer()
		return nil, gerror.Newf("生成模板失败:%+v", err)
	}
	r.Exit()
	return nil, nil
}
