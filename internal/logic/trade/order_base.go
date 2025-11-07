package trade

import (
	"context"
	//"github.com/casbin/casbin/v2/model"
	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/consts"
	"yinglianai.com/utility/code"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderBase struct{}

func init() {
	service.RegisterOrderBase(NewOrderBase())
}

func NewOrderBase() *sOrderBase {
	return &sOrderBase{}
}

// Get 读取订单
func (s *sOrderBase) Get(ctx context.Context, id any) (out *entity.OrderBase, err error) {
	var list []*entity.OrderBase
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sOrderBase) Gets(ctx context.Context, id any) (list []*entity.OrderBase, err error) {
	list, err = dao.OrderBase.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderBase) Find(ctx context.Context, in *do.OrderBaseListInput) (out []*entity.OrderBase, err error) {
	out, err = dao.OrderBase.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderBase) List(ctx context.Context, in *do.OrderBaseListInput) (out *do.OrderBaseListOutput, err error) {
	out, err = dao.OrderBase.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderBase) Add(ctx context.Context, in *do.OrderBase) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderBase.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderBase) Edit(ctx context.Context, in *do.OrderBase) (affected int64, err error) {
	_, err = dao.OrderBase.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderBase) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderBase.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// IsOrderReturnable 判断订单是否具备可退款的基础条件
// 以下条件，即返回不可退款
// 1.订单不存在（trade_order_base表 no found）
// 2.订单已取消（order_state_id, 2070-已取消/已作废）
// 3.订单处于售后关闭状态（return_state_id, 售后关闭-40）
// 4.订单处于售后中状态，即售后申请等待商家处理（return_state_id, 售后申请等待商家处理-20）
func (s *sOrderBase) IsOrderReturnable(ctx context.Context, in *model.BuyerOrderReturnInput) (o *entity.OrderBase, err error) {
	//1.订单不存在（trade_order_base表 no found）
	orderFounds, errFound := s.Find(ctx, &do.OrderBaseListInput{
		Where: do.OrderBase{
			OrderId:      in.OrderId,
			BuyerStoreId: in.StoreId,
		},
	})

	if errFound != nil {
		return nil, errFound
	}
	if len(orderFounds) == 0 {
		//订单不存在
		return nil, gerror.NewCode(code.OrderNoExists)
	}
	orderFound := orderFounds[0]
	//2.订单已取消（order_state_id, 2070-已取消/已作废）
	if orderFound.OrderStateId == consts.ORDER_STATE_CANCEL {
		return nil, gerror.NewCode(code.OrderAlreadyCancel)
	}

	//3.订单处于售后关闭状态（return_state_id, 售后关闭-40）
	if model.OrderReturnStateEnum(orderFound.ReturnStateId) == consts.ReturnStateClose {
		return nil, gerror.NewCode(code.OrderReturnClose)
	}

	//4.订单处于售后中状态，即售后申请等待商家处理（return_state_id, 售后申请等待商家处理-20）
	if model.OrderReturnStateEnum(orderFound.ReturnStateId) == consts.ReturnStateApplying {
		return nil, gerror.NewCode(code.OrderReturnApplying)
	}

	//6. 检查订单是否已支付，未支付，也不需要退款
	orderInfos, errInfo := dao.OrderInfo.Find(ctx, &do.OrderInfoListInput{
		Where: do.OrderInfo{
			OrderId:      in.OrderId,
			BuyerStoreId: in.StoreId,
		},
	})

	if errInfo != nil {
		return nil, errInfo
	}
	if len(orderInfos) == 0 {
		//订单不存在
		return nil, gerror.NewCode(code.OrderNoExists)
	}
	if orderInfos[0].OrderIsPaid != consts.ORDER_PAID_STATE_YES {
		//订单未付款，无需退款
		return nil, gerror.New("订单未支付，无需退款")
	}
	// 开始支持赊账支付的退款
	//if orderInfos[0].PaymentTypeId == consts.PAYMENT_TYPE_CREDIT {
	//	return nil, gerror.New("赊账支付，暂不支持退款")
	//}

	// 所有基础条件过滤完毕，即可返回true
	return orderFound, nil
}
