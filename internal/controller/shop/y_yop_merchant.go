package shop

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	AdminYopMerchant = cAdminYopMerchant{}
)

type cAdminYopMerchant struct{}

func (c *cAdminYopMerchant) Index(ctx context.Context, req *shop.AdminIndexYopMerchantReq) (res *shop.AdminIndexYopMerchantRes, err error) {
	in := &model.YopListMerchantInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	in.Where.StoreId = req.StoreId
	out, err := service.PaymentYop().ListMerchant(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*shop.AdminIndexYopMerchantRes)(out), nil
}

// Create 创建一个新的入驻
func (c *cAdminYopMerchant) Create(ctx context.Context, req *shop.AdminCreateYopMerchantReq) (res *shop.AdminCreateYopMerchantRes, err error) {
	in := &model.YopCreateMerchantInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjYopMerchant, "创建易宝商户")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjYopMerchant, fmt.Sprintf("创建易宝商户"), res.MerId)
	}()
	out, err := service.PaymentYop().CreateMerchant(ctx, in)
	if err != nil {
		return nil, err
	}
	return &shop.AdminCreateYopMerchantRes{MerId: out}, nil
}

// Edit 编辑易宝内容
func (c *cAdminYopMerchant) Edit(ctx context.Context, req *shop.AdminEditYopMerchantReq) (res *shop.AdminEditYopMerchantRes, err error) {
	in := &model.YopEditMerchantInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActEdit, consts.LogObjYopMerchant, "更新易宝商户")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActEdit, consts.LogObjYopMerchant, fmt.Sprintf("更新易宝商户"), req.MerId)
	}()
	_, err = service.PaymentYop().EditMerchant(ctx, in)
	if err != nil {
		return nil, err
	}
	return &shop.AdminEditYopMerchantRes{}, nil
}

// Show 展示易宝内容
func (c *cAdminYopMerchant) Show(ctx context.Context, req *shop.AdminShowYopMerchantReq) (res *shop.AdminShowYopMerchantRes, err error) {
	out, err := service.PaymentYop().GetMerchant(ctx, &model.YopDetailMerchantInput{
		MerId:   req.MerId,
		StoreId: req.StoreId,
	})
	if err != nil {
		return nil, err
	}
	return (*shop.AdminShowYopMerchantRes)(out), nil
}

// SubmitAudit 提交易宝审核
func (c *cAdminYopMerchant) SubmitAudit(ctx context.Context, req *shop.AdminSubmitAuditYopMerchantReq) (res *shop.AdminSubmitAuditYopMerchantRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjYopMerchant, "提交审核易宝商户")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjYopMerchant, fmt.Sprintf("提交审核易宝商户"), req.MerId)
	}()
	err = service.PaymentYop().SubmitAudit(ctx, &model.YopSubmitAuditMerchantInput{
		MerId:   req.MerId,
		StoreId: req.StoreId,
	})
	if err != nil {
		return nil, err
	}
	return
}

// FetchStatus 拉取易宝状态
func (c *cAdminYopMerchant) FetchStatus(ctx context.Context, req *shop.AdminFetchStatusYopMerchantReq) (res *shop.AdminFetchStatusYopMerchantRes, err error) {
	err = service.PaymentYop().FetchStatus(ctx, &model.YopFetchStatusMerchantInput{
		MerId:   req.MerId,
		StoreId: req.StoreId,
	})
	if err != nil {
		return nil, err
	}
	return
}
