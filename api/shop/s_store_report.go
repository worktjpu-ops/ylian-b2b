package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 自定义报表: 获取报表列表接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerReportListReq struct {
	g.Meta `path:"/shop/report/list" tags:"自定义报表" method:"get" summary:"获取报表列表接口" auth:"res:SellerConfig:r"`
	model.PaginationInput
	Search     string   `json:"search"         v:"y_search"` // 搜索(报表名字)
	ReportKeys []string `json:"report_keys"`
}

type SellerReportListRes model.StoreReportListOutput

type SellerReportAddReq struct {
	g.Meta          `path:"/shop/report/add" tags:"自定义报表" method:"post" summary:"新增报表接口" auth:"res:SellerConfig:c"`
	ReportKey       string `json:"report_key"`
	ReportName      string `json:"report_name"`
	QueryConditions string `json:"query_conditions"`
}

type SellerReportAddRes struct {
	ReportId int64 `json:"report_id"`
}

type SellerReportEditReq struct {
	g.Meta          `path:"/shop/report/edit" tags:"自定义报表" method:"post" summary:"编辑报表接口" auth:"res:SellerConfig:u"`
	ReportId        int64  `json:"report_id"`
	ReportName      string `json:"report_name"`
	QueryConditions string `json:"query_conditions"`
}

type SellerReportEditRes struct{}

type SellerReportRemoveReq struct {
	g.Meta    `path:"/shop/report/remove" tags:"自定义报表" method:"post" summary:"删除报表接口" auth:"res:SellerConfig:d"`
	ReportIds []int64 `json:"report_ids"`
}

type SellerReportRemoveRes struct{}

type SellerReportDetailReq struct {
	g.Meta   `path:"/shop/report/detail" tags:"自定义报表" method:"get" summary:"报表详情接口" auth:"res:SellerConfig:r"`
	ReportId int64 `json:"report_id"`
}

type SellerReportDetailRes model.StoreReportDetailOutput
