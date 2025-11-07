package shop

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerStoreReport = cSellerStoreReport{}
)

type cSellerStoreReport struct{}

func (c *cSellerStoreReport) List(ctx context.Context, req *shop.SellerReportListReq) (res *shop.SellerReportListRes, err error) {
	res = &shop.SellerReportListRes{
		Items: make([]*entity.StoreReport, 0),
	}

	storeId := service.BizCtx().GetStoreId(ctx)

	input := model.StoreReportListInput{
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.StoreReport.Columns().UpdatedAt,
			Page: req.Page,
			Size: req.Size,
		},
		Where: do.StoreReport{
			StoreId: storeId,
		},
	}
	//搜索报表名字
	if !g.IsEmpty(req.Search) {
		input.BaseList.WhereLike = []*ml.WhereExt{
			{
				Column: dao.StoreReport.Columns().ReportName,
				Val:    "%" + req.Search + "%",
				Symbol: ml.LIKE,
			},
		}
	}
	//指定报表类型
	if !g.IsEmpty(req.ReportKeys) {
		input.BaseList.WhereExt = append(input.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.StoreReport.Columns().ReportKey,
			Val:    req.ReportKeys,
			Symbol: ml.EQ,
		})
	}

	result, err := service.StoreReport().List(ctx, &input)
	if err != nil {
		return res, err
	}
	res = (*shop.SellerReportListRes)(result)
	return res, nil
}

func (c *cSellerStoreReport) Add(ctx context.Context, req *shop.SellerReportAddReq) (res *shop.SellerReportAddRes, err error) {
	input := model.StoreReportAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	report, errAdd := service.StoreReport().Add(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}
	res = &shop.SellerReportAddRes{
		ReportId: report.ReportId,
	}
	return res, nil
}

func (c *cSellerStoreReport) Edit(ctx context.Context, req *shop.SellerReportEditReq) (res *shop.SellerReportEditRes, err error) {
	input := model.StoreReportEditInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	report, errGet := service.StoreReport().Get(ctx, req.ReportId)
	if errGet != nil || report == nil {
		return res, errGet
	}

	if report.StoreId != int64(input.StoreId) {
		return res, nil
	}

	_, errEdit := service.StoreReport().Edit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}
	res = &shop.SellerReportEditRes{}
	return res, nil
}

func (c *cSellerStoreReport) Remove(ctx context.Context, req *shop.SellerReportRemoveReq) (res *shop.SellerReportRemoveRes, err error) {
	input := model.StoreReportListInput{
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.StoreReport.Columns().UpdatedAt,
		},
		Where: do.StoreReport{
			StoreId:  service.BizCtx().GetStoreId(ctx),
			ReportId: req.ReportIds,
		},
	}

	result, err := service.StoreReport().Find(ctx, &input)
	if err != nil {
		return res, err
	}

	if len(result) != len(req.ReportIds) {
		return res, nil
	}

	_, errRemove := service.StoreReport().Remove(ctx, req.ReportIds)

	if errRemove != nil {
		return nil, errRemove
	}
	res = &shop.SellerReportRemoveRes{}
	return res, nil
}

func (c *cSellerStoreReport) Detail(ctx context.Context, req *shop.SellerReportDetailReq) (res *shop.SellerReportDetailRes, err error) {
	report, errGet := service.StoreReport().Get(ctx, req.ReportId)
	if errGet != nil || report == nil {
		return res, errGet
	}

	storeId := service.BizCtx().GetStoreId(ctx)
	if report.StoreId != int64(storeId) {
		return res, nil
	}

	if errScan := gconv.Scan(report, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}
