package store

import (
	"context"
	"math"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreReport struct{}

func init() {
	service.RegisterStoreReport(NewStoreReport())
}

func NewStoreReport() *sStoreReport {
	return &sStoreReport{}
}

// List 获取列表
func (s *sStoreReport) List(ctx context.Context, in *model.StoreReportListInput) (out *model.StoreReportListOutput, err error) {
	m := dao.StoreReport.Filter(ctx, &in.BaseList, in.Where)
	out = &model.StoreReportListOutput{
		Page:  in.Page,
		Size:  in.Size,
		Items: make([]*entity.StoreReport, 0),
	}

	err = m.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	if err != nil || out.Records == 0 {
		return out, err
	}

	return out, nil
}

// Add 新增
func (s *sStoreReport) Add(ctx context.Context, in *model.StoreReportAddInput) (out *model.StoreReportAddOutput, err error) {
	out = &model.StoreReportAddOutput{
		ReportId: 0,
	}

	reportId, errAdd := dao.StoreReport.Add(ctx, in)
	if errAdd != nil {
		return out, errAdd
	}

	out.ReportId = reportId

	return out, nil
}

// Add 新增
func (s *sStoreReport) Edit(ctx context.Context, in *model.StoreReportEditInput) (out *model.StoreReportEditOutput, err error) {
	out = &model.StoreReportEditOutput{}

	_, errAdd := dao.StoreReport.Edit(ctx, in.ReportId, &do.StoreReport{
		ReportName:      in.ReportName,
		QueryConditions: in.QueryConditions,
	})
	if errAdd != nil {
		return out, errAdd
	}

	return out, nil
}

// Get 获取一行
func (s *sStoreReport) Get(ctx context.Context, id any) (out *entity.StoreReport, err error) {
	out, err = dao.StoreReport.Get(ctx, id)

	if err != nil {
		return nil, err
	}

	return out, nil
}

// Remove 删除多行
func (s *sStoreReport) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreReport.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, nil
}

// Find 查询数据
func (s *sStoreReport) Find(ctx context.Context, in *model.StoreReportListInput) (out []*entity.StoreReport, err error) {
	out = make([]*entity.StoreReport, 0)

	out, err = dao.StoreReport.Find(ctx, &in.BaseList, in.Where)

	if err != nil {
		return nil, err
	}

	return out, nil
}
