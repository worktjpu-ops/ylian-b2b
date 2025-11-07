package shop

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	YShop = cYShop{}
)

type cYShop struct{}

func (c *cYShop) SellerIndex(ctx context.Context, req *shop.YSellerIndexStoreReq) (res *shop.YSellerIndexStoreRes, err error) {
	input := model.StoreManageListInput{}

	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.StoreNameLike = req.StoreName
	var result, errSrv = service.StoreBase().GetList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	return (*shop.YSellerIndexStoreRes)(result), nil
}

func (c *cYShop) SellerEnableStore(ctx context.Context, req *shop.YSellerEnableStoreReq) (res *shop.YSellerEnableStoreRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActEnable, consts.LogObjStore, "启用店铺", req.StoreId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActEnable, consts.LogObjStore, fmt.Sprintf("启用店铺"), req.StoreId)
	}()
	err = service.StoreBase().EnableStore(ctx, req.StoreId)
	return
}

func (c *cYShop) SellerDisableStore(ctx context.Context, req *shop.YSellerDisableStoreReq) (res *shop.YSellerDisableStoreRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActEnable, consts.LogObjStore, "启用店铺", req.StoreId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActEnable, consts.LogObjStore, fmt.Sprintf("启用店铺"), req.StoreId)
	}()
	err = service.StoreBase().DisableStore(ctx, req.StoreId)
	return
}

func (c *cYShop) SellerAudit(ctx context.Context, req *shop.YSellerAuditReq) (res *shop.YSellerAuditRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjStore, "审核", req.StoreId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjStore, fmt.Sprintf("审核"), req.StoreId)
	}()
	var in *model.StoreAuditInput
	if req.State == consts.StoreStateAuditPassed {
		in = &model.StoreAuditInput{
			StoreId:     req.StoreId,
			State:       consts.StoreStateAuditPassed,
			AuditRemark: "颖链后台审核通过",
		}
	} else if req.State == consts.StoreStateAuditFailed {
		in = &model.StoreAuditInput{
			StoreId:     req.StoreId,
			State:       consts.StoreStateAuditFailed,
			AuditRemark: "颖链后台审核不通过",
		}
	} else {
		return nil, gerror.New("参数错误")
	}
	err = service.StoreInfo().AuditState(ctx, in)
	return
}

func (c *cYShop) YSellerAutoAuditReq(ctx context.Context, req *shop.YSellerAutoAuditReq) (res *shop.YSellerAutoAuditRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjStore, "审核", req.StoreId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjStore, fmt.Sprintf("审核"), req.StoreId)
	}()

	store, err := service.StoreInfo().Get(ctx, req.StoreId)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, gerror.New("数据有误")
	}
	_, err = dao.StoreInfo.EditWhere(ctx, &do.StoreInfoListInput{
		Where: do.StoreInfo{StoreId: req.StoreId},
	}, &do.StoreInfo{IsEnableAudit: !store.IsEnableAudit})
	if err != nil {
		return nil, err
	}
	return
}

func (c *cYShop) SellerBindStore(ctx context.Context, req *shop.YSellerBindStoreReq) (res *shop.YSellerBindStoreRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActEdit, consts.LogObjStore, "绑定采购商", req.StoreId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActEdit, consts.LogObjStore, fmt.Sprintf("绑定采购商"), req.StoreId)
	}()
	err = service.StoreCustomer().BatchBindStore(ctx, &model.BatchBindBuyerInput{
		StoreId:       req.StoreId,
		BuyerStoreIds: req.BuyerStoreIds,
		SellerId:      consts.ADMIN_PLANTFORM_USERID,
		Scene:         "YlBind",
	})
	return
}

func (c *cYShop) SellerShowDiscount(ctx context.Context, req *shop.YSellerShowDiscountReq) (res *shop.YSellerShowDiscountRes, err error) {
	res = &shop.YSellerShowDiscountRes{}
	out, err := service.StorePayActivity().Find(ctx, &do.StorePayActivityListInput{
		Where: do.StorePayActivity{
			StoreId: req.StoreId,
		},
	})

	if err != nil {
		return res, err
	}

	if len(out) > 0 {
		res.CashDiscount = out[0].CashDiscount
	}
	return
}

func (c *cYShop) SellerUpdateDiscount(ctx context.Context, req *shop.YSellerUpdateDiscountReq) (res *shop.YSellerUpdateDiscountRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActEdit, consts.LogObjStore, "设置供应商折扣", req.StoreId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActEdit, consts.LogObjStore, fmt.Sprintf("设置供应商折扣"), req.StoreId)
	}()
	old, err := service.StorePayActivity().Find(ctx, &do.StorePayActivityListInput{
		Where: do.StorePayActivity{StoreId: req.StoreId},
	})

	if err != nil {
		return res, err
	}

	if len(old) > 0 {
		payActivityId := old[0].PayActivityId

		_, err = service.StorePayActivity().Edit(ctx, &do.StorePayActivity{
			StoreId:       req.StoreId,
			PaymentTypeId: req.PaymentTypeId,
			CashDiscount:  req.CashDiscount,
			PayActivityId: payActivityId,
		})

	} else {
		_, err = service.StorePayActivity().Add(ctx, &do.StorePayActivity{
			StoreId:       req.StoreId,
			PaymentTypeId: req.PaymentTypeId,
			CashDiscount:  req.CashDiscount,
		})
	}
	return
}
