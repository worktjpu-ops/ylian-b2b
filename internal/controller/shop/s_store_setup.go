package shop

import (
	"context"
	"sort"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerStoreSetup = cSellerStoreSetup{}
)

type cSellerStoreSetup struct{}

func (c *cSellerStoreSetup) Detail(ctx context.Context, req *shop.SellerSetupReq) (res *shop.SellerSetupRes, err error) {
	var result, errList = service.StoreSetup().Get(ctx, service.BizCtx().GetStoreId(ctx))
	if errList != nil {
		return nil, errList
	}
	if result == nil {
		return &shop.SellerSetupRes{
			StoreId:             service.BizCtx().GetStoreId(ctx),
			IsEnableAudit:       false,
			OrderProcess:        "",
			ReturnProcess:       "",
			OrderFullPayAudit:   false,
			OrderFullPayFinance: false,
			SplitOrder:          false,
			ShippedExpired:      72,
			ShippedWillExpired:  24,
			FriendApplyAudit:    false,
			IsWts:               true,
			OrderProcessVo:      service.StoreSetup().GetOrderMustProcess(ctx),
			ReturnProcessVo:     make([]uint, 0),
		}, nil
	}
	res = (*shop.SellerSetupRes)(result)

	return res, nil
}

func (c *cSellerStoreSetup) OrderProcessSetup(ctx context.Context, req *shop.SellerOrderProcessSetupSaveReq) (res *shop.SellerSetupSaveRes, err error) {
	orderMustProcess := service.StoreSetup().GetOrderMustProcess(ctx)
	if g.IsEmpty(req.OrderProcess) {
		return nil, gerror.New("订单流程必须包含必经节点")
	}
	for _, v := range orderMustProcess {
		isExists := false
		for _, v1 := range req.OrderProcess {
			if v == v1 {
				isExists = true
			}
		}
		if !isExists {
			return nil, gerror.New("订单流程必须包含必经节点")
		}
	}

	sort.Slice(req.OrderProcess, func(i, j int) bool {
		return req.OrderProcess[i] < req.OrderProcess[j]
	})
	sort.Slice(req.ReturnProcess, func(i, j int) bool {
		return req.ReturnProcess[i] < req.ReturnProcess[j]
	})

	input := do.StoreSetup{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.OrderProcess = gconv.String(req.OrderProcess)
	input.ReturnProcess = gconv.String(req.ReturnProcess)
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errAdd = service.StoreSetup().Save(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerSetupSaveRes{}

	return res, nil
}

func (c *cSellerStoreSetup) OrderSetup(ctx context.Context, req *shop.SellerOrderSetupSaveReq) (res *shop.SellerSetupSaveRes, err error) {

	input := do.StoreSetup{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errAdd = service.StoreSetup().Save(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerSetupSaveRes{}

	return res, nil
}

func (c *cSellerStoreSetup) CustomerSetup(ctx context.Context, req *shop.SellerCustomerSetupSaveReq) (res *shop.SellerSetupSaveRes, err error) {
	input := do.StoreSetup{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errAdd = service.StoreSetup().Save(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerSetupSaveRes{}

	return res, nil
}
