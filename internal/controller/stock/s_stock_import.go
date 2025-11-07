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
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

// DownloadTpl 下载模板
func (c *cSellerStock) DownloadTpl(ctx context.Context, _ *stock.SellerStockTplReq) (res *stock.SellerStockEmptyRes, err error) {
	r := g.RequestFromCtx(ctx)

	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+"stock_tpl.xlsx")
	errSrv := service.Stock().DownloadTpl(ctx, r.Response.BufferWriter)
	if errSrv != nil {
		r.Response.ClearBuffer()
		return nil, gerror.Newf("生成模板失败:%+v", err)
	}
	r.Exit()
	return nil, nil
}

// Import 导入库存
func (c *cSellerStock) Import(ctx context.Context, req *stock.SellerStockImportExcelReq) (res *stock.SellerStockImportExcelRes, err error) {
	err = c.checkFile(req.File, []string{"xlsx"}, 1024*1024*10)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActImport, consts.LogObjStock, "导入入库单失败")
			return
		}
		desc := fmt.Sprintf("导入入库: %s", res.StockId)
		_ = service.LogAction().Success(ctx, consts.LogActImport, consts.LogObjStock, desc, res.StockId)
	}()
	result, err := service.Stock().Import(ctx, &model.SellerStockImportInput{File: req.File})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerStockImportExcelRes)(result), nil
}

func (c *cSellerStock) checkFile(file *ghttp.UploadFile, ext []string, size int64) error {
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

func (c *cSellerStock) isValidPath(allow, want string) error {
	if gfile.RealPath(allow) != allow {
		allow = gfile.Abs(gfile.Join(gfile.Pwd(), allow))
	}
	wantFilename := gfile.Abs(gfile.Join(allow, want))
	valid := strings.HasPrefix(wantFilename, allow)
	if !valid {
		return gerror.New("文件不存在")
	}
	return nil
}

func (c *cSellerStock) ImportReport(ctx context.Context, req *stock.SellerStockImportErrReportReq) (res *stock.SellerStockEmptyRes, err error) {
	r := g.RequestFromCtx(ctx)
	err = c.isValidPath("data/tmp/excel", req.Filename)
	if err != nil {
		return nil, err
	}
	r.Response.ServeFileDownload(gfile.Join("data/tmp/excel", req.Filename))
	return nil, nil
}
