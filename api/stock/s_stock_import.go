package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"yinglianai.com/internal/model"
)

type SellerStockTplReq struct {
	g.Meta `path:"/stock/tpl" tags:"库存" method:"get" summary:"下载模板接口" auth:"res:SelleStock:r"`
}

type SellerStockEmptyRes struct{}

type SellerStockImportExcelReq struct {
	g.Meta `path:"/stock/import" tags:"库存" method:"post" summary:"库存导入接口" auth:"res:SelleStock:c"`

	File *ghttp.UploadFile `json:"file" type:"file" v:"required#请上传文件"`
}

type SellerStockImportExcelRes model.SellerStockImportOutput

type SellerStockImportErrReportReq struct {
	g.Meta   `path:"/stock/import/err_report" tags:"库存" method:"get" summary:"下载错误报告" auth:"res:SelleStock:r"`
	Filename string `json:"filename" v:"required#请输入文件名"`
}
