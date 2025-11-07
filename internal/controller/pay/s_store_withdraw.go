package pay

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
	"yinglianai.com/utility/desensitize"
)

var (
	SellerStoreWithdrawal = cSellerStoreWithdrawal{}
)

type cSellerStoreWithdrawal struct{}

func (c *cSellerStoreWithdrawal) Index(ctx context.Context, req *pay.SellerIndexWithdrawReq) (res *pay.SellerIndexWithdrawRes, err error) {
	in := &model.ConsumeWithdrawListInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if req.Search != "" {
		in.BaseList.WhereLike = append(in.BaseList.WhereLike, &ml.WhereExt{
			Column: dao.ConsumeWithdraw.Columns().OrderId,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	in.BaseList.Sidx = dao.ConsumeWithdraw.Columns().RequestTime
	in.BaseList.Sort = "desc"
	in.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	out, err := service.ConsumeWithdraw().List(ctx, in)
	if err != nil {
		return nil, err
	}
	for i := range out.Items {
		out.Items[i].CardName = desensitize.ChineseName(out.Items[i].CardName)
		out.Items[i].CardCode = desensitize.BankCard(out.Items[i].CardCode)
	}
	err = gconv.Scan(out, &res)
	return
}

func (c *cSellerStoreWithdrawal) Store(ctx context.Context, req *pay.SellerStoreWithdrawReq) (res *pay.SellerStoreWithdrawRes, err error) {
	in := &model.ConsumeWithdrawCreateInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	in.StoreId = service.BizCtx().GetStoreId(ctx)
	in.UserId = service.BizCtx().GetUserId(ctx)

	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjWithdraw, "新增申请提现失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjWithdraw, "新增申请提现成功", res.WithdrawId)
	}()

	out, err := service.ConsumeWithdraw().Create(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*pay.SellerStoreWithdrawRes)(out)
	return
}
