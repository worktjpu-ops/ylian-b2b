package pay

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	AdminStoreWithdrawal = cAdminStoreWithdrawal{}
)

type cAdminStoreWithdrawal struct{}

func (c *cAdminStoreWithdrawal) Index(ctx context.Context, req *pay.AdminIndexWithdrawReq) (res *pay.AdminIndexWithdrawRes, err error) {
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
			Column: dao.ConsumeWithdraw.Columns().RequestId,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	in.BaseList.Sidx = dao.ConsumeWithdraw.Columns().RequestTime
	in.BaseList.Sort = "desc"
	out, err := service.ConsumeWithdraw().List(ctx, in)
	return (*pay.AdminIndexWithdrawRes)(out), nil
}

func (c *cAdminStoreWithdrawal) Audit(ctx context.Context, req *pay.AdminAuditWithdrawReq) (res *pay.AdminAuditWithdrawRes, err error) {
	in := &model.ConsumeWithdrawAuditInput{}
	if err = gconv.Scan(req, &in); err != nil {
		return nil, err
	}
	if req.State == consts.WithdrawApplicationStatusRejected && req.OperatorRemark == "" {
		return nil, gerror.New("请填写拒绝原因")
	}
	in.UserId = service.BizCtx().GetUserId(ctx)
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjWithdraw, "审核申请提现失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjWithdraw, "审核申请提现成功", req.WithdrawId)
	}()

	err = service.ConsumeWithdraw().Audit(ctx, in)
	return nil, err
}

func (c *cAdminStoreWithdrawal) LastBalance(ctx context.Context, _ *pay.AdminShowWithdrawBalanceReq) (res *pay.AdminShowWithdrawBalanceRes, err error) {
	balance, err := service.PaymentYop().QueryAccountBalance(ctx, "")
	if err != nil {
		return nil, err
	}

	return &pay.AdminShowWithdrawBalanceRes{YopBalance: balance}, err
}
