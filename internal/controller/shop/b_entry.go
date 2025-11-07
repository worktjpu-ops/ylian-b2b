package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	BuyerEntry = cBuyerEntry{}
)

type cBuyerEntry struct{}

func (c *cBuyerEntry) EntryRecord(ctx context.Context, req *shop.BuyerEntryRecordListReq) (res *shop.BuyerEntryRecordListRes, err error) {
	input := do.StoreInfoListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.StoreEntry().GetEntryRecordList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}

func (c *cBuyerEntry) GetEntryDetail(ctx context.Context, req *shop.BuyerEntryReq) (res *shop.BuyerEntryRes, err error) {

	var result, errSrv = service.StoreEntry().GetMyBuyerEntry(ctx, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.BuyerEntryRes)(result)

	return res, nil
}

func (c *cBuyerEntry) GetEntryCache(ctx context.Context, req *shop.BuyerEntryCacheReq) (res *shop.BuyerEntryCacheRes, err error) {

	var result, errSrv = service.StoreEntry().GetBuyerEntryCache(ctx, service.BizCtx().GetUserId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.BuyerEntryCacheRes)(result)

	return res, nil
}

func (c *cBuyerEntry) AddCache(ctx context.Context, req *shop.BuyerEntryAddCacheReq) (res *shop.BuyerEntryAddCacheRes, err error) {

	input := model.BuyerStoreEntryInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.UserId = service.BizCtx().GetUserId(ctx)

	errSrv := service.StoreEntry().SaveBuyerEntryCache(ctx, input.UserId, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.BuyerEntryAddCacheRes{}
	return res, nil
}

// FirstEntry 首次提交企业认证（门店）
func (c *cBuyerEntry) FirstEntry(ctx context.Context, req *shop.BuyerEntryAddReq) (res *shop.BuyerEntryAddRes, err error) {

	input := model.BuyerStoreEntryInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.UserId = service.BizCtx().GetUserId(ctx)

	errSrv := service.StoreEntry().BuyerAddEntry(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.BuyerEntryAddRes{}
	return res, nil
}

// GroupFirstEntry 首次提交企业认证（集团）
func (c *cBuyerEntry) GroupFirstEntry(ctx context.Context, req *shop.BuyerGroupEntryAddReq) (res *shop.BuyerGroupEntryAddRes, err error) {

	input := model.BuyerStoreEntryInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.UserId = service.BizCtx().GetUserId(ctx)

	errSrv := service.StoreEntry().BuyerGroupAddEntry(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.BuyerGroupEntryAddRes{}
	return res, nil
}

// ReEntry 重新提交企业认证
func (c *cBuyerEntry) ReEntry(ctx context.Context, req *shop.BuyerEntryEditReq) (res *shop.BuyerEntryEditRes, err error) {
	input := model.BuyerStoreEntryInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.UserId = service.BizCtx().GetUserId(ctx)

	errSrv := service.StoreEntry().BuyerEditEntry(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.BuyerEntryEditRes{}
	return res, nil
}

// ReEntryGroup 重新提交企业认证
func (c *cBuyerEntry) ReEntryGroup(ctx context.Context, req *shop.BuyerEntryEditGroupReq) (res *shop.BuyerEntryEditGroupRes, err error) {
	input := model.BuyerStoreEntryInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	if errScan := gconv.Scan(req.AuditEnterprise, &input.AuditEnterprise); errScan != nil {
		return nil, errScan
	}
	input.CompanyType = consts.CompanyTypeEnterprise
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.UserId = service.BizCtx().GetUserId(ctx)

	errSrv := service.StoreEntry().BuyerEditEntry(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &shop.BuyerEntryEditGroupRes{}
	return res, nil
}
