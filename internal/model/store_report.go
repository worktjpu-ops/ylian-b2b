package model

import (
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type StoreReportListInput struct {
	ml.BaseList
	Where do.StoreReport // 查询条件
}

type StoreReportListOutput = ml.Pagination[*entity.StoreReport]

type StoreReportAddInput struct {
	StoreId         uint   `json:"store_id"`
	ReportKey       string `json:"report_key"`
	ReportName      string `json:"report_name"`
	QueryConditions string `json:"query_conditions"`
}

type StoreReportAddOutput struct {
	ReportId int64 `json:"report_id"`
}

type StoreReportEditInput struct {
	ReportId        int64  `json:"report_id"`
	StoreId         uint   `json:"store_id"`
	ReportName      string `json:"report_name"`
	QueryConditions string `json:"query_conditions"`
}

type StoreReportEditOutput struct {
}

type StoreReportDetailOutput struct {
	entity.StoreReport
}
