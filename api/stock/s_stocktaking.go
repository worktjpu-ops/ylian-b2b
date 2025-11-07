package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"yinglianai.com/internal/model"
)

// SellerStocktakingReq 库存盘点列表
type SellerStocktakingReq struct {
	g.Meta `path:"/stocktaking/list" tags:"库存盘点" method:"get" summary:"库存盘点列表" auth:"res:SellerStocktaking:r"`
	model.PaginationInput

	Search      string `json:"search"      v:"y_search"`                                                                 // 搜索盘点单号
	AuditStatus int    `json:"audit_status" v:"required|in:-1,0,1,2" d:"-1" dc:"审核状态(-1为全部状态，未选定状态)：0-待审核，1-已审核，2-已作废" ` //
	WarehouseId int    `json:"warehouse_id"      `                                                                       // 仓库编号
	model.TimeRange
}

type SellerStocktakingRes model.StocktakingListOutput

// SellerStocktakingDetailReq 库存盘点详细
type SellerStocktakingDetailReq struct {
	g.Meta `path:"/stocktaking/detail" tags:"库存盘点" method:"get" summary:"库存盘点明细" auth:"res:SellerStocktaking:r"`
	model.PaginationInput

	AuditId string `json:"audit_id" v:"required#请输入盘点单号" ` //库存盘点单号
	//Search      string   `json:"search"      v:"y_search"` // 搜索
}

type SellerStocktakingDetailRes model.StocktakingDetailOutput

// SellerStocktakingBaseReq 库存盘点Base信息
type SellerStocktakingBaseReq struct {
	g.Meta `path:"/stocktaking/base" tags:"库存盘点" method:"get" summary:"库存盘点base信息" auth:"res:SellerStocktaking:r"`

	AuditId string `json:"audit_id" v:"required#请输入盘点单号" ` //库存盘点单号
}

type SellerStocktakingBaseRes model.StocktakingBaseOutput

// SellerStocktakingAddReq 新增库存盘点
type SellerStocktakingAddReq struct {
	g.Meta           `path:"/stocktaking/add" tags:"库存盘点" method:"post" summary:"新增库存盘点" auth:"res:SellerStocktaking:c"`
	WarehouseId      int                      `json:"warehouse_id"  v:"required#请输入盘点仓库"    `                    // 仓库编号
	StocktakingItems []*model.StocktakingItem `json:"stocktaking_items"                 v:"required#请输入盘点商品SKU"` // 盘点商品
	AuditRemark      string                   `json:"audit_remark"                  `                            // 备注
}

type SellerStocktakingAddRes struct {
	AuditId string `json:"audit_id"` //库存盘点单号
}

// SellerStocktakingAuditReq 库存盘点审核
type SellerStocktakingAuditReq struct {
	g.Meta      `path:"/stocktaking/audit" tags:"库存盘点" method:"post" summary:"库存盘点审核" auth:"res:SellerStocktaking:u"`
	AuditId     string `json:"audit_id"`     //库存盘点单号
	AuditStatus int    `json:"audit_status"` //审核状态：0-待审核，1-已审核，2-已作废
}

type SellerStocktakingAuditRes struct{}

// SellerStocktakingExportReq 库存盘点导出
type SellerStocktakingExportReq struct {
	g.Meta  `path:"/stocktaking/export" tags:"库存盘点" method:"get" summary:"库存盘点导出" auth:"res:SellerStocktaking:r"`
	AuditId string `json:"audit_id"` //库存盘点单号
}

type SellerStocktakingExportRes struct{}

// SellerStocktakingImportReq 库存盘点导出
type SellerStocktakingImportReq struct {
	g.Meta `path:"/stocktaking/import" tags:"库存盘点" method:"post" summary:"库存盘点导入" auth:"res:SellerStocktaking:c"`

	File *ghttp.UploadFile `json:"file" type:"file" v:"required#请上传文件"`
}

type SellerStocktakingImportRes model.StocktakingImportOutput

// SellerStocktakingTplEmptyReq 导出空白盘点模板
type SellerStocktakingTplEmptyReq struct {
	g.Meta `path:"/stocktaking/tpl/empty" tags:"库存盘点" method:"get" summary:"下载模板接口（空白盘点模板）" auth:"res:SellerStocktaking:r"`
}

// SellerStocktakingTplWarehouseReq 导出仓库盘点模板
type SellerStocktakingTplWarehouseReq struct {
	g.Meta      `path:"/stocktaking/tpl/warehouse" tags:"库存盘点" method:"get" summary:"下载模板接口（仓库盘点模板）" auth:"res:SellerStocktaking:r"`
	WarehouseId int `json:"warehouse_id"  v:"required#请输入盘点仓库"    ` // 仓库编号
}

// SellerStocktakingTplProductReq 导出商品盘点模板
type SellerStocktakingTplProductReq struct {
	g.Meta      `path:"/stocktaking/tpl/product" tags:"库存盘点" method:"get" summary:"下载模板接口（商品盘点模板）" auth:"res:SellerStocktaking:r"`
	WarehouseId int    `json:"warehouse_id"  v:"required#请输入盘点仓库"    `  // 仓库编号
	GroupId     []uint `json:"group_id"    where:"IN"                 ` // 商品分租
}

type SellerStocktakingTplRes struct{}
