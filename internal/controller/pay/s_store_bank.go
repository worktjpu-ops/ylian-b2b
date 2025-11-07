package pay

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerStoreBanks = cSellerStoreBanks{}
)

type cSellerStoreBanks struct{}

func (c *cSellerStoreBanks) Index(ctx context.Context, req *pay.SellerIndexStoreBankReq) (res *pay.SellerIndexStoreBankRes, err error) {
	in := &model.StoreBankListInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.IsEnable != nil {
		in.Where.Enable = req.IsEnable
	}
	if len(req.AccountTypeId) > 0 {
		in.Where.SettlementAccountTypeId = req.AccountTypeId
	}
	in.BaseList.Sidx = "bing_time"
	in.BaseList.Sort = "desc"
	in.StoreId = service.BizCtx().GetStoreId(ctx)
	out, err := service.StoreBank().List(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*pay.SellerIndexStoreBankRes)(out), nil
}

func (c *cSellerStoreBanks) Store(ctx context.Context, req *pay.SellerStoreStoreBankReq) (res *pay.SellerStoreStoreBankRes, err error) {
	in := &model.StoreBankCreateInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	in.StoreId = service.BizCtx().GetStoreId(ctx)
	in.UserId = service.BizCtx().GetUserId(ctx)

	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjStoreBank, "新增账户失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjStoreBank, "编辑账户成功", res.BankId)
	}()

	out, err := service.StoreBank().Create(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*pay.SellerStoreStoreBankRes)(out)
	return
}

func (c *cSellerStoreBanks) show(ctx context.Context, req *pay.SellerShowStoreBankReq) (res *pay.SellerShowStoreBankRes, err error) {

	return
}

func (c *cSellerStoreBanks) EditState(ctx context.Context, req *pay.SellerUpdateStateStoreBankReq) (res *pay.SellerUpdateStateStoreBankRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActEdit, consts.LogObjStoreBank, "编辑账户状态失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActEdit, consts.LogObjStoreBank, "编辑账户状态成功", req.BankId)
	}()
	enable := false
	if req.State == "enable" {
		enable = true
	}
	err = service.StoreBank().EditState(ctx, &model.StoreBankEditInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
		BankId:  req.BankId,
		Enable:  enable,
	})
	return
}

func (c *cSellerStoreBanks) Destroy(ctx context.Context, req *pay.SellerDestroyStoreBankReq) (res *pay.SellerDestroyStoreBankRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActDel, consts.LogObjStoreBank, "删除账户失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActDel, consts.LogObjStoreBank, "删除账户成功", req.BankId)
	}()
	err = service.StoreBank().Remove(ctx, &model.StoreBankRemoveInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
		BankId:  req.BankId,
	})
	return
}
