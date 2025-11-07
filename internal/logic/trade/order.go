package trade

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/grpool"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sOrder struct{}

func init() {
	service.RegisterOrder(NewOrder())
}

func NewOrder() *sOrder {
	return &sOrder{}
}

// GetDetailForBuyer 读取订单
func (s *sOrder) GetDetailForBuyer(ctx context.Context, orderId string) (detail *model.BuyerOrderDetailVo, err error) {
	return NewOrderDetailLogic().Do(ctx, orderId)
}

// GetListForBuyer H5订单列表
func (s *sOrder) GetListForBuyer(ctx context.Context, in *model.BuyerOrderListInput) (out *model.BuyerOrderListOutput, err error) {
	return NewOrderListLogic().Do(ctx, in)
}

// Add 新增
func (s *sOrder) Add(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddOutput, err error) {
	l := NewOrderCreateLogic()
	if err := l.PreCheckParams(ctx, in); err != nil {
		return nil, err
	}
	return l.Create(ctx, in)
}

// Edit 新增
func (s *sOrder) Edit(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddOutput, err error) {
	l := NewOrderCreateLogic()
	if err := l.PreCheckParams(ctx, in); err != nil {
		return nil, err
	}
	return l.SellerUpdate(ctx, in)
}

// Preview 预览
func (s *sOrder) Preview(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddOutput, err error) {
	return NewOrderCreateLogic().Preview(ctx, in)
}

// Cancel 取消订单
func (s *sOrder) Cancel(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error) {
	flag = false
	//开启事务
	errTX := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err = s.DoCancel(ctx, orderId, orderStateNote)
		return err
	})
	if errTX == nil {
		flag = true
	}
	return flag, errTX
}

// ReturnCancel 取消订单（专门适用于退款场景，并且属于全部或全额退款）
func (s *sOrder) ReturnCancel(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error) {
	flag = false
	//开启事务
	errTX := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		orderInfo, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
		if errOrderInfo != nil {
			return errOrderInfo
		}
		if orderInfo == nil {
			return gerror.NewCode(code.OrderNoExists)
		}

		// 修改订单状态
		_, errEditNextState := s.EditNextState(ctx, orderId, orderInfo.OrderStateId, consts.ORDER_STATE_CANCEL, orderStateNote)
		if errEditNextState != nil {
			return errEditNextState
		}

		// 取消发票
		_, errOrderInvoice := service.OrderInvoice().RemoveWhere(ctx, &do.OrderInvoiceListInput{
			Where: do.OrderInvoice{
				OrderId:       orderId,
				InvoiceStatus: 0,
			},
		})
		if errOrderInvoice != nil {
			return gerror.NewCode(code.OrderCancelFail, "取消发票失败！")
		}

		return nil

	})
	if errTX == nil {
		flag = true
	}
	return flag, errTX
}

// DoCancel 取消订单
func (s *sOrder) DoCancel(ctx context.Context, orderId string, orderStateNote string) error {
	orderInfo, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}
	if orderInfo == nil {
		return gerror.NewCode(code.OrderNoExists)
	}

	// 判断是否可以取消
	if !service.OrderInfo().IfCancel(ctx, orderInfo.OrderStateId) {
		return gerror.NewCode(code.OrderCancelFail, "无符合取消条件的订单")
	}

	// 订单部分发货，不可取消
	if orderInfo.OrderIsShipped != consts.ORDER_SHIPPED_STATE_NO {
		return gerror.NewCode(code.OrderCancelFail, "订单部分发货，不可取消，请联系商家！")
	}
	if orderInfo.OrderIsOut != consts.ORDER_PICKING_STATE_NO {
		return gerror.NewCode(code.OrderCancelFail, "订单已出库，不可取消，请联系商家！")
	}

	// 赊账支付能取消，其他类型支付不能取消
	if orderInfo.OrderIsPaid != consts.ORDER_PAID_STATE_NO &&
		orderInfo.PaymentTypeId != consts.PAYMENT_TYPE_DELIVER &&
		orderInfo.PaymentTypeId != consts.PAYMENT_TYPE_OFFLINE {
		return gerror.NewCode(code.OrderCancelFail, "订单已付款，不可取消，请联系合作客户！")
	}

	// 待发货状态可能存在退款单
	// 判断是否存在未处理的退款单
	orderStates := []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING}
	if array.InArray(orderStates, orderInfo.OrderStateId) {
		if err := service.SellerOrderReturn().CheckOrderIsAllReturn(ctx, orderId); err != nil {
			return err
		}
	}

	// 释放冻结库存
	if errRollBackPicking := s.DoReleaseFrozenStock(ctx, orderId); errRollBackPicking != nil {
		return errRollBackPicking
	}

	// 修改订单状态
	_, errEditNextState := s.EditNextState(ctx, orderId, orderInfo.OrderStateId, consts.ORDER_STATE_CANCEL, orderStateNote)
	if errEditNextState != nil {
		return errEditNextState
	}

	// 取消发票
	_, errOrderInvoice := service.OrderInvoice().RemoveWhere(ctx, &do.OrderInvoiceListInput{
		Where: do.OrderInvoice{
			OrderId:       orderId,
			InvoiceStatus: 0,
		},
	})
	if errOrderInvoice != nil {
		return gerror.NewCode(code.OrderCancelFail, "取消发票失败！")
	}

	return nil
}

// SetPaidYes 支付完成
func (s *sOrder) SetPaidYes(ctx context.Context, orderId string) (flag bool, err error) {
	flag = false
	info, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}
	if info == nil {
		return false, gerror.NewCode(code.OrderNoExists)
	}

	if info.OrderStateId == consts.ORDER_STATE_WAIT_PAY && info.OrderIsPaid != consts.ORDER_PAID_STATE_YES {
		//库存是否足够
		orderItemList, errOrderItem := service.OrderItem().Find(ctx, &do.OrderItemListInput{
			Where: do.OrderItem{OrderId: orderId},
		})

		if errOrderItem != nil {
			return false, errOrderItem
		}
		// todo: 支付锁定放到支付前
		//for _, item := range orderItemList {
		//	// start 判断增加冻结库存
		//	if item.OrderItemInventoryLock == consts.PT_INVENTORY_PAY_LOCK {
		//		affected, errLockSkuStock := service.ProductItem().LockSkuStock(ctx, item.ItemId, item.OrderItemQuantity)
		//		if affected == 0 || errLockSkuStock != nil {
		//
		//			g.Log().Error(ctx, fmt.Sprintf("更改: %d 冻结库存失败!", item.ItemId), consts.ERR_NOT_DEFINITION)
		//
		//			//库存不足，走自动退款流程
		//			_, errCancel := s.Cancel(ctx, orderId, fmt.Sprintf("%d 库存不足，取消订单!", item.ItemId))
		//			if errCancel != nil {
		//				g.Log().Error(ctx, "取消订单失败!", errCancel)
		//			}
		//
		//			return false, err
		//		}
		//	}
		//}

		//获取订单的下一条状态
		nextOrderStateId, errNextOrderStateId := s.getNextOrderStateId(ctx, info)
		if errNextOrderStateId != nil {
			return false, errNextOrderStateId
		}
		_, errEditNextState := s.EditNextState(ctx, orderId, info.OrderStateId, nextOrderStateId, "付款")
		if errEditNextState != nil {
			return false, errEditNextState
		}
		if err := s.dealOrderAutoAudit(ctx, info, nextOrderStateId); err != nil {
			return false, err
		}
		//更新支付状态
		_, errEditOrderInfo := dao.OrderInfo.Edit(ctx, orderId, &do.OrderInfo{
			OrderIsPaid: consts.ORDER_PAID_STATE_YES,
			PaymentTime: gtime.Now(),
		})
		if errEditOrderInfo != nil {
			return false, errEditOrderInfo
		}

		// 读取订单商品，更新销量
		for _, orderItem := range orderItemList {
			productId := orderItem.ProductId
			orderItemQuantity := orderItem.OrderItemQuantity
			_, errIncrement := dao.ProductIndex.Increment(ctx, productId, dao.ProductIndex.Columns().ProductSaleNum, orderItemQuantity)
			if errIncrement != nil {
				return false, errIncrement
			}
		}

		//更新发票订单支付状态
		queryWrapper := &do.OrderInvoiceListInput{
			Where: do.OrderInvoice{OrderId: orderId},
		}
		_, errEditWhere := dao.OrderInvoice.EditWhere(ctx, queryWrapper, &do.OrderInvoice{OrderIsPaid: true})
		if errEditWhere != nil {
			return false, errEditWhere
		}

	} else {
		return false, gerror.NewCode(code.OrderPayFail, "未更改到符合条件的订单！")
	}

	return flag, err
}

// SetOnlyPaidYes 支付完成,只修改支付状态，不修改订单状态
func (s *sOrder) SetOnlyPaidYes(ctx context.Context, orderId string, paymentTime *gtime.Time) (flag bool, err error) {
	flag = false
	info, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}
	if info == nil {
		return false, gerror.NewCode(code.OrderNoExists)
	}

	if !strings.Contains(info.StateProcess, gvar.New(consts.ORDER_STATE_WAIT_PAY).String()) && info.OrderIsPaid != consts.ORDER_PAID_STATE_YES {
		//库存是否足够
		orderItemList, errOrderItem := service.OrderItem().Find(ctx, &do.OrderItemListInput{
			Where: do.OrderItem{OrderId: orderId},
		})

		if errOrderItem != nil {
			return false, errOrderItem
		}

		//更新支付状态
		_, errEditOrderInfo := dao.OrderInfo.Edit(ctx, orderId, &do.OrderInfo{
			OrderIsPaid: consts.ORDER_PAID_STATE_YES,
			PaymentTime: paymentTime,
		})
		if errEditOrderInfo != nil {
			return false, errEditOrderInfo
		}

		// 读取订单商品，更新销量
		for _, orderItem := range orderItemList {
			productId := orderItem.ProductId
			orderItemQuantity := orderItem.OrderItemQuantity
			_, errIncrement := dao.ProductIndex.Increment(ctx, productId, dao.ProductIndex.Columns().ProductSaleNum, orderItemQuantity)
			if errIncrement != nil {
				return false, errIncrement
			}
		}

		//更新发票订单支付状态
		queryWrapper := &do.OrderInvoiceListInput{
			Where: do.OrderInvoice{OrderId: orderId},
		}
		_, errEditWhere := dao.OrderInvoice.EditWhere(ctx, queryWrapper, &do.OrderInvoice{OrderIsPaid: true})
		if errEditWhere != nil {
			return false, errEditWhere
		}

	} else {
		return false, gerror.NewCode(code.OrderPayFail, "未更改到符合条件的订单！")
	}

	return flag, err
}

// dealOrderAutoAudit 处理订单自动审核
func (s *sOrder) dealOrderAutoAudit(ctx context.Context, info *entity.OrderInfo, nextOrderStateId uint) error {
	setup, errSetup := service.StoreSetup().Get(ctx, info.StoreId)
	if errSetup != nil {
		return errSetup
	}
	//todo 确认需求
	if info.PaymentTypeId != consts.PAYMENT_TYPE_ONLINE {
		return nil
	}

	var errNextOrderStateId error
	if setup != nil && setup.OrderFullPayAudit && nextOrderStateId == consts.ORDER_STATE_WAIT_REVIEW {
		info.OrderStateId = nextOrderStateId
		nextOrderStateId, errNextOrderStateId = s.getNextOrderStateId(ctx, info)
		if errNextOrderStateId != nil {
			return errNextOrderStateId
		}
		_, errEditNextState := s.EditNextState(ctx, info.OrderId, info.OrderStateId, nextOrderStateId, "订单支付全款时自动审核通过")
		if errEditNextState != nil {
			return errEditNextState
		}
	}
	if setup != nil && setup.OrderFullPayFinance && nextOrderStateId == consts.ORDER_STATE_WAIT_FINANCE_REVIEW {
		info.OrderStateId = nextOrderStateId
		nextOrderStateId, errNextOrderStateId = s.getNextOrderStateId(ctx, info)
		if errNextOrderStateId != nil {
			return errNextOrderStateId
		}
		_, errEditNextState := s.EditNextState(ctx, info.OrderId, info.OrderStateId, nextOrderStateId, "订单支付全款时自动审核通过")
		if errEditNextState != nil {
			return errEditNextState
		}
	}
	return nil
}

// Review 审核订单
func (s *sOrder) Review(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error) {
	info, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}
	if info == nil {
		return false, gerror.NewCode(code.OrderNoExists)
	}
	if !(info.OrderStateId == consts.ORDER_STATE_WAIT_REVIEW ||
		info.OrderStateId == consts.ORDER_STATE_WAIT_PAY &&
			model.OrderTypeEnum(info.OrderType) == consts.OrderTypeSellerCreate) {
		return false, gerror.New("未更改到符合条件的订单！")
	}
	errTX := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		//获取订单的下一条状态
		nextOrderStateId, errNextOrderStateId := s.getNextOrderStateId(ctx, info)
		if errNextOrderStateId != nil {
			return errNextOrderStateId
		}
		// 供应商创建的订单，可以从待付款进行审核
		if info.OrderStateId == consts.ORDER_STATE_WAIT_PAY && model.OrderTypeEnum(info.OrderType) == consts.OrderTypeSellerCreate {
			if nextOrderStateId == consts.ORDER_STATE_WAIT_REVIEW {
				nextOrderStateId, errNextOrderStateId = s.getNextOrderStateId(ctx, info)
				if errNextOrderStateId != nil {
					return errNextOrderStateId
				}
			}
		}
		_, err = s.EditNextState(ctx, orderId, info.OrderStateId, nextOrderStateId, orderStateNote)
		if err != nil {
			return err
		}
		return nil
	})
	if errTX != nil {
		return false, errTX
	}

	return true, nil
}

// Finance 财务审核
func (s *sOrder) Finance(ctx context.Context, orderId string, orderStateNote string) (flag bool, err error) {
	info, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}
	if info == nil {
		return false, gerror.NewCode(code.OrderNoExists)
	}

	if info.OrderStateId != consts.ORDER_STATE_WAIT_FINANCE_REVIEW {
		return false, gerror.New("未更改到符合条件的订单！")
	}

	errTX := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		//获取订单的下一条状态
		nextOrderStateId, errNextOrderStateId := s.getNextOrderStateId(ctx, info)
		if errNextOrderStateId != nil {
			return errNextOrderStateId
		}
		flag, err = s.EditNextState(ctx, orderId, info.OrderStateId, nextOrderStateId, orderStateNote)

		if err != nil {
			return err
		}
		return nil
	})
	if errTX != nil {
		return false, errTX
	}
	return true, nil
}

// Picking 出库审核
func (s *sOrder) Picking(ctx context.Context, in *model.OrderPickingInput) error {
	//判断前置条件
	if _, err := s.CheckOrderReturnWaiting(ctx, in.OrderId); err != nil {
		return err
	}

	info, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}
	if info == nil {
		return gerror.NewCode(code.OrderNoExists)
	}

	if info.OrderStateId != consts.ORDER_STATE_PICKING {
		return gerror.New("未更改到符合条件的订单！")
	}
	//开启事务
	errTX := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		state, errDoReviewPicking := NewPickingLogic().Do(ctx, in)
		if errDoReviewPicking != nil {
			return errDoReviewPicking
		}

		if state == consts.ORDER_PICKING_STATE_YES {
			//获取订单的下一条状态
			nextOrderStateId, errNextOrderStateId := s.getNextOrderStateId(ctx, info)
			if errNextOrderStateId != nil {
				return errNextOrderStateId
			}
			_, errEditNextState := s.EditNextState(ctx, in.OrderId, info.OrderStateId, nextOrderStateId, in.BillRemark)

			if errEditNextState != nil {
				return errEditNextState
			}
		} else {
			return s.addOrderStateLog(ctx, in.OrderId, info.OrderStateId, info.OrderStateId, in.BillRemark)
		}

		return nil
	})
	if errTX != nil {
		return errTX
	}
	return nil
}

// CheckOrderReturnWaiting 判断是否有待审核售后订单条件限制
func (s *sOrder) CheckOrderReturnWaiting(ctx context.Context, orderId string) (flag bool, err error) {
	out, err := dao.OrderReturn.FindKey(ctx,
		&do.OrderReturnListInput{
			Where: do.OrderReturn{OrderId: orderId, ReturnStateId: consts.ReturnStateCustomerSubmit},
		},
	)

	if err != nil {
		return false, err
	}

	if len(out) > 0 {
		return false, gerror.New(fmt.Sprintf("有待处理的退款或者退货单: %s，请先处理！", gstr.JoinAny(out, ",")))
	}

	return true, nil
}

// Shipping 发货
func (s *sOrder) Shipping(ctx context.Context, in *model.OrderShippingInput) error {
	//判断前置条件
	_, err := s.CheckOrderReturnWaiting(ctx, in.OrderId)
	if err != nil {
		return err
	}

	info, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}
	if info == nil {
		return gerror.NewCode(code.OrderNoExists)
	}

	if !service.OrderInfo().IfShipping(ctx, info.OrderStateId) {
		return gerror.NewCode(code.OrderShippingFail, "未更改到符合条件的订单！")
	}
	errTX := dao.OrderInfo.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		state, errDoReviewShipping := NewOrderShippingLogic().Shipping(ctx, in)
		if errDoReviewShipping != nil {
			return errDoReviewShipping
		}
		if state == consts.ORDER_SHIPPED_STATE_YES {
			//获取订单的下一条状态
			nextOrderStateId, errNextOrderStateId := s.getNextOrderStateId(ctx, info)
			if errNextOrderStateId != nil {
				return errNextOrderStateId
			}

			//当前状态可能为待配货，下一个状态为代发货，则直接更改为已发货。
			if nextOrderStateId == consts.ORDER_STATE_WAIT_SHIPPING {
				nextOrderStateId = consts.ORDER_STATE_SHIPPED
			}

			_, errEditNextState := s.EditNextState(ctx, in.OrderId, info.OrderStateId, nextOrderStateId, in.LogisticsRemark)

			if errEditNextState != nil {
				return errEditNextState
			}
		} else {
			return s.addOrderStateLog(ctx, in.OrderId, info.OrderStateId, info.OrderStateId, in.LogisticsRemark)
		}
		return nil
	})
	if errTX != nil {
		return errTX
	}
	return nil
}

// Receive 收货
func (s *sOrder) Receive(ctx context.Context, in *model.OrderReceiveInput) (flag bool, err error) {
	info, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}
	if info == nil {
		return false, gerror.NewCode(code.OrderNoExists)
	}

	if info.OrderStateId != consts.ORDER_STATE_SHIPPED {
		return false, gerror.New("未更改到符合条件的订单！")
	}

	errTx := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		state, errDoReviewShipping := s.DoReviewReceive(ctx, in)
		if errDoReviewShipping != nil {
			return errDoReviewShipping
		}
		if state == consts.ORDER_RECEIVE_STATE_YES {
			//获取订单的下一条状态
			nextOrderStateId, errNextOrderStateId := s.getNextOrderStateId(ctx, info)
			if errNextOrderStateId != nil {
				return errNextOrderStateId
			}
			flagEditNextState, errEditNextState := s.EditNextState(ctx, in.OrderId, info.OrderStateId, nextOrderStateId, in.OrderStateNote)

			if errEditNextState != nil {
				return errEditNextState
			}

			if flagEditNextState {
				// 分销功能。目前付款成功发放佣金，此处为收货后发放
				fxSettleType := service.ConfigBase().GetStr(ctx, "fx_settle_type", "receive")

				if fxSettleType == "receive" {
					_, errDistributionOrder := service.DistributionOrder().SettleDistributionUserOrder(ctx, in.OrderId)
					if errDistributionOrder != nil {
						return errDistributionOrder
					}
				}
			}
		}
		return nil
	})
	if errTx != nil {
		return false, errTx
	}

	return true, nil
}

// StateReBack 状态退回
func (s *sOrder) StateReBack(ctx context.Context, in *model.OrderStatReBackInput) error {
	info, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}
	if info == nil {
		return gerror.NewCode(code.OrderNoExists)
	}

	if !(info.OrderStateId == consts.ORDER_STATE_WAIT_FINANCE_REVIEW ||
		info.OrderStateId == consts.ORDER_STATE_PICKING &&
			info.OrderIsOut == consts.ORDER_PICKING_STATE_NO) {
		return gerror.New("未更改到符合条件的订单！")
	}
	if in.OrderStateId != consts.ORDER_STATE_WAIT_REVIEW && in.OrderStateId != consts.ORDER_STATE_WAIT_FINANCE_REVIEW {
		return gerror.New("参数错误")
	}

	errTX := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		//获取订单的下一条状态
		//nextOrderStateId, errNextOrderStateId := service.OrderInfo().GetPreOrderStateId(ctx, info)
		//if errNextOrderStateId != nil {
		//	return errNextOrderStateId
		//}
		_, err := s.EditPreState(ctx, in.OrderId, info.OrderStateId, in.OrderStateId, in.Reason)

		if err != nil {
			return err
		}
		return nil
	})
	if errTX != nil {
		return errTX
	}
	return nil
}

// getNextOrderStateId 读取启用配置，根据当前orderStateId获得下一状态 sc_order_process
func (s *sOrder) getNextOrderStateId(ctx context.Context, info *entity.OrderInfo) (nextOrderStateId uint, err error) {
	return service.OrderInfo().GetNextOrderStateId(ctx, info)
}

// EditNextState 修改订单为下一个待处理状态
func (s *sOrder) EditNextState(ctx context.Context, orderId string, orderStateId uint, nextOrderStateId uint, orderStateNote string) (flag bool, err error) {
	//下一个状态存在
	if consts.ORDER_STATE_CANCEL != nextOrderStateId {
		ss := global.StateIdRow
		if !array.InArray(ss, nextOrderStateId) {
			return false, gerror.New("订单下个状态不符合配置要求！")
		}
	}

	//必须更新到记录
	num, errEdit := dao.OrderBase.EditWhere(ctx,
		&do.OrderBaseListInput{Where: do.OrderBase{OrderId: orderId, OrderStateId: orderStateId}},
		&do.OrderBase{OrderStateId: nextOrderStateId},
	)
	if errEdit != nil {
		return false, errEdit
	}

	if num <= 0 {
		return false, gerror.New("未更改到符合条件的订单！")
	}

	//订单信息更改
	oldInfo := do.OrderInfo{OrderId: orderId, OrderStateId: orderStateId}
	newInfo := &do.OrderInfo{OrderStateId: nextOrderStateId}

	if consts.ORDER_STATE_CANCEL != nextOrderStateId {
		switch orderStateId {
		case consts.ORDER_STATE_WAIT_PAY:
			//newInfo.OrderIsPaid = true //放入支付回调更改
		case consts.ORDER_STATE_WAIT_REVIEW:
			oldInfo.OrderIsReview = false
			newInfo.OrderIsReview = true
			newInfo.ReviewAt = gtime.Now()
		case consts.ORDER_STATE_WAIT_FINANCE_REVIEW:
			oldInfo.OrderFinanceReview = false
			newInfo.OrderFinanceReview = true
			newInfo.FinanceReviewAt = gtime.Now()
		case consts.ORDER_STATE_PICKING:
			//oldInfo.OrderIsOut = []int{consts.ORDER_PICKING_STATE_NO, consts.ORDER_PICKING_STATE_PART}
			newInfo.OrderIsOut = consts.ORDER_PICKING_STATE_YES
		case consts.ORDER_STATE_WAIT_SHIPPING:
			//发货完成状态已经修改，
			//oldInfo.OrderIsShipped = []int{consts.ORDER_SHIPPED_STATE_NO, consts.ORDER_SHIPPED_STATE_PART}
			newInfo.OrderIsShipped = consts.ORDER_SHIPPED_STATE_YES
		case consts.ORDER_STATE_SHIPPED:
			//oldInfo.OrderIsReceived = false
			newInfo.OrderIsReceived = consts.ORDER_RECEIVE_STATE_YES
			newInfo.OrderReceivedTime = gtime.Now()
		default:

		}
	}

	//必须更新到记录
	num, errOrderInfo := dao.OrderInfo.EditWhere(ctx, &do.OrderInfoListInput{Where: oldInfo}, newInfo)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}

	if num <= 0 {
		return false, gerror.New("未更改到符合条件的订单！")
	}
	user := service.BizCtx().GetUser(ctx)

	var userId uint
	var userAccount string

	if user != nil {
		userId = service.BizCtx().GetUser(ctx).UserId
		userAccount = service.BizCtx().GetUser(ctx).UserAccount
	}

	//添加日志
	_, err = dao.OrderStateLog.Add(ctx, &do.OrderStateLog{
		OrderId:         orderId,
		OrderStateId:    nextOrderStateId,
		OrderStatePreId: orderStateId,
		UserId:          userId,
		UserAccount:     userAccount,
		OrderStateNote:  orderStateNote,
		OrderStateTime:  gtime.Now(),
	})

	return true, nil
}

// EditPreState 回退处理状态
func (s *sOrder) EditPreState(ctx context.Context, orderId string, orderStateId uint, preOrderStateId uint, orderStateNote string) (flag bool, err error) {
	//订单信息更改
	oldInfo := do.OrderInfo{OrderId: orderId, OrderStateId: orderStateId}
	newInfo := &do.OrderInfo{OrderStateId: preOrderStateId}

	switch orderStateId {
	case consts.ORDER_STATE_WAIT_FINANCE_REVIEW:
		newInfo.OrderIsReview = false
	case consts.ORDER_STATE_PICKING:
		switch preOrderStateId {
		case consts.ORDER_STATE_WAIT_REVIEW:
			newInfo.OrderIsReview = false
			newInfo.OrderFinanceReview = false
		case consts.ORDER_STATE_WAIT_FINANCE_REVIEW:
			newInfo.OrderFinanceReview = false
		default:
			return false, gerror.New("订单状态不符合要求！")
		}
	}
	//必须更新到记录
	num, errEdit := dao.OrderBase.EditWhere(ctx,
		&do.OrderBaseListInput{Where: do.OrderBase{OrderId: orderId, OrderStateId: orderStateId}},
		&do.OrderBase{OrderStateId: preOrderStateId},
	)
	if errEdit != nil {
		return false, errEdit
	}
	if num <= 0 {
		return false, gerror.New("未更改到符合条件的订单！")
	}
	//必须更新到记录
	num, errOrderInfo := dao.OrderInfo.EditWhere(ctx, &do.OrderInfoListInput{Where: oldInfo}, newInfo)
	if errOrderInfo != nil {
		return false, errOrderInfo
	}
	if num <= 0 {
		return false, gerror.New("未更改到符合条件的订单！")
	}
	user := service.BizCtx().GetUser(ctx)

	var userId uint
	var userAccount string

	if user != nil {
		userId = service.BizCtx().GetUser(ctx).UserId
		userAccount = service.BizCtx().GetUser(ctx).UserAccount
	}

	//添加日志
	_, err = dao.OrderStateLog.Add(ctx, &do.OrderStateLog{
		OrderId:         orderId,
		OrderStateId:    preOrderStateId,
		OrderStatePreId: orderStateId,
		UserId:          userId,
		UserAccount:     userAccount,
		OrderStateNote:  orderStateNote,
		OrderStateTime:  gtime.Now(),
	})

	return true, nil
}
func (s *sOrder) addOrderStateLog(ctx context.Context, orderId string, orderStateId uint, nextOrderStateId uint, orderStateNote string) error {
	user := service.BizCtx().GetUser(ctx)

	var userId uint
	var userAccount string

	if user != nil {
		userId = service.BizCtx().GetUser(ctx).UserId
		userAccount = service.BizCtx().GetUser(ctx).UserAccount
	}

	//添加日志
	_, err := dao.OrderStateLog.Add(ctx, &do.OrderStateLog{
		OrderId:         orderId,
		OrderStateId:    nextOrderStateId,
		OrderStatePreId: orderStateId,
		UserId:          userId,
		UserAccount:     userAccount,
		OrderStateNote:  orderStateNote,
		OrderStateTime:  gtime.Now(),
	})

	return err
}

// DoReleaseFrozenStock 出库审核 - 逻辑封装 - 涉及进销存
func (s *sOrder) DoReleaseFrozenStock(ctx context.Context, orderId string) error {
	orderInfo, errOrderInfo := dao.OrderInfo.Get(ctx, orderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}

	//订单商品
	orderItems, errOrderItem := dao.OrderItem.Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: orderId}})
	if errOrderItem != nil {
		return errOrderItem
	}
	if orderInfo == nil || len(orderItems) == 0 {
		return gerror.NewCode(code.OrderCancelFail, "订单不存在")
	}

	// 释放冻结库存
	for i := range orderItems {
		if orderItems[i].OrderItemInventoryLock == consts.PT_INVENTORY_ORDER_LOCK ||
			orderInfo.OrderIsPaid == consts.ORDER_PAID_STATE_YES && orderItems[i].OrderItemInventoryLock == consts.PT_INVENTORY_PAY_LOCK {

			releaseQuantity := orderItems[i].OrderItemQuantity

			// 释放冻结库存
			if releaseQuantity == 0 {
				continue
			}
			unitRate, errUnit := service.OrderItem().GetSkuUnitRate(ctx, orderItems[i].OrderItemId, orderItems[i].UnitId)
			if errUnit != nil {
				return errUnit
			}
			affected, errReleaseSkuStock := service.ProductItem().ReleaseSkuStock(ctx, orderItems[i].ItemId, releaseQuantity*unitRate)
			if errReleaseSkuStock != nil {
				return errReleaseSkuStock
			}
			if affected == 0 {
				return gerror.NewCode(code.OrderCancelFail, fmt.Sprintf("释放: %d 冻结库存失败!", orderItems[i].ItemId))
			}
		}
	}

	return nil
}

// DoReleaseItemFrozenStock 出库审核 - 逻辑封装 - 涉及进销存 (商品Item SKU级别的库存释放)
func (s *sOrder) DoReleaseItemFrozenStock(ctx context.Context, orderItemId uint64) error {
	//订单商品
	orderItem, errOrderItem := dao.OrderItem.Get(ctx, orderItemId)
	if errOrderItem != nil {
		return errOrderItem
	}

	orderInfo, errOrderInfo := dao.OrderInfo.Get(ctx, orderItem.OrderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}

	// 释放冻结库存
	if orderItem.OrderItemInventoryLock == consts.PT_INVENTORY_ORDER_LOCK ||
		orderInfo.OrderIsPaid == consts.ORDER_PAID_STATE_YES && orderItem.OrderItemInventoryLock == consts.PT_INVENTORY_PAY_LOCK {

		unitRate, errUnit := service.OrderItem().GetSkuUnitRate(ctx, orderItem.OrderItemId, orderItem.UnitId)
		if errUnit != nil {
			return errUnit
		}

		releaseQuantity := orderItem.OrderItemQuantity * unitRate

		// 释放冻结库存
		if releaseQuantity > 0 {
			affected, errReleaseSkuStock := service.ProductItem().ReleaseSkuStock(ctx, orderItem.ItemId, releaseQuantity)
			if errReleaseSkuStock != nil {
				return errReleaseSkuStock
			}
			if affected == 0 {
				return gerror.NewCode(code.OrderCancelFail, fmt.Sprintf("释放: %d 冻结库存失败!", orderItem.ItemId))
			}
		}
	}

	return nil
}

// DoReviewReceive 收货审核
func (s *sOrder) DoReviewReceive(ctx context.Context, in *model.OrderReceiveInput) (state uint, err error) {
	state = consts.ORDER_RECEIVE_STATE_NO

	// 订单商品
	orderItems, errOrderItem := dao.OrderItem.Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: in.OrderId}})
	if errOrderItem != nil || len(orderItems) == 0 {
		g.Log().Error(ctx, "订单不存在", err, orderItems)
		return state, gerror.New("订单不存在")
	}
	// 已收货商品
	receiveItems, errOrderItemReceive := dao.OrderItemReceive.Find(ctx, &do.OrderItemReceiveListInput{Where: do.OrderItemReceive{OrderId: in.OrderId}})
	if errOrderItemReceive != nil {
		return state, errOrderItemReceive
	}
	// 差量商品
	receiveItemMp := make(map[uint64]*model.ReceiveItem)
	orderItemMp := make(map[uint64]*entity.OrderItem)
	// 待出库的SKU
	for _, orderItem := range orderItems {
		//todo 扣除同意退货数量
		receiveItemMp[orderItem.ItemId] = &model.ReceiveItem{
			ItemId:          orderItem.ItemId,
			ReceiveQuantity: int(orderItem.OrderItemQuantity),
		}
		orderItemMp[orderItem.ItemId] = orderItem
	}
	// 待出库的SKU - 已出库的
	for _, item := range receiveItems {
		if !g.IsEmpty(item.ItemId) {
			if _, ok := receiveItemMp[uint64(item.ItemId)]; !ok {
				return state, gerror.New("订单中不存在该商品")
			} else {
				receiveItemMp[uint64(item.ItemId)].ReceiveQuantity = 0
			}
		}
	}

	// 全部收货
	receiveItemWaiting := make(map[uint64]*model.ReceiveItem)
	if in.ReceiveFlag {
		receiveItemWaiting = receiveItemMp
	} else {
		// 指定的出库商品及数量，需要判断是否符合receiveItemMp中的要求。
		for _, item := range in.Items {
			if _, ok := receiveItemMp[item.ItemId]; !ok {
				return state, gerror.New("订单中不存在该商品")
			}
			if receiveItemMp[item.ItemId].ReceiveQuantity <= 0 {
				continue
			}

			receiveItemWaiting[item.ItemId] = &model.ReceiveItem{
				ItemId:          item.ItemId,
				ReceiveQuantity: receiveItemMp[item.ItemId].ReceiveQuantity,
			}
		}
	}

	if g.IsEmpty(receiveItemWaiting) {
		return state, gerror.New(fmt.Sprintf("无待收货数据 '%s'", in.OrderId))
	}

	for itemId, pickingItem := range receiveItemWaiting {
		// 获取订单商品信息
		orderItem, ok := orderItemMp[itemId]
		if !ok {
			return state, gerror.New("无订单商品信息")
		}
		if pickingItem.ReceiveQuantity <= 0 {
			continue
		}

		receiveItem := do.OrderItemReceive{
			OrderId:           in.OrderId,
			OrderItemId:       orderItem.OrderItemId,
			BuyerId:           service.BizCtx().GetUserId(ctx),
			BuyerStoreId:      orderItem.BuyerStoreId,
			StoreId:           orderItem.StoreId,
			ProductId:         orderItem.ProductId,
			ProductName:       orderItem.ProductName,
			ItemId:            orderItem.ItemId,
			ItemName:          orderItem.ItemName,
			OrderItemQuantity: orderItem.OrderItemQuantity,
			ReceiveQuantity:   pickingItem.ReceiveQuantity,
		}

		if _, errOrderItemReceiveAdd := dao.OrderItemReceive.Add(ctx, &receiveItem); errOrderItemReceiveAdd != nil {
			return state, errOrderItemReceiveAdd
		}

		receiveItemMp[itemId].ReceiveQuantity -= pickingItem.ReceiveQuantity
	}

	//判断是否已经全部出库， 需要修改订单状态
	state = consts.ORDER_RECEIVE_STATE_YES
	for _, pickingItem := range receiveItemMp {
		if pickingItem.ReceiveQuantity > 0 {
			state = consts.ORDER_RECEIVE_STATE_PART
			break
		}
	}

	_, errOrderInfo := dao.OrderInfo.Edit(ctx, in.OrderId, &do.OrderInfo{OrderIsReceived: state, OrderReceivedTime: gtime.Now()})
	if errOrderInfo != nil {
		return state, errOrderInfo
	}

	return state, nil
}

func (s *sOrder) CancelActivity(ctx context.Context, orderId string) (flag bool, err error) {
	// 如果此订单是是拼团生成的订单，取消后要转让团长或改变状态为拼团失败
	// 查找订单关联的团
	activityGroupQueryWrapper := &do.ActivityGroupbookingHistoryListInput{
		Where: do.ActivityGroupbookingHistory{OrderId: orderId, GbEnable: g.Slice{consts.ACTIVITY_GROUPBOOKING_INEFFECTIVE, consts.ACTIVITY_GROUPBOOKING_UNDERWAY}},
	}

	bookingHistory, err := dao.ActivityGroupbookingHistory.FindOne(ctx, activityGroupQueryWrapper)
	if err != nil {
		return false, err
	}

	if bookingHistory != nil {
		gbId := bookingHistory.GbId
		gbhId := bookingHistory.GbhId

		// 查找团的所有关联的订单
		historyQueryWrapper := &do.ActivityGroupbookingHistoryListInput{
			Where: do.ActivityGroupbookingHistory{GbId: gbId},
		}

		histories, err := dao.ActivityGroupbookingHistory.Find(ctx, historyQueryWrapper)
		if err != nil {
			return false, err
		}

		// 如果团目前只关联了一个订单，订单取消同时团也作废，如果已经关联一个以上订单，取消订单同时将团转让给其他参团者
		if len(histories) == 1 && histories[0].OrderId == orderId {
			// 团只有自己（有唯一历史记录，且订单号是自己的订单号），取消订单则拼团失败
			activityGroupbooking := &do.ActivityGroupbooking{GbId: gbId, GbEnable: consts.ACTIVITY_GROUPBOOKING_FAIL}
			// 取消团
			_, err = dao.ActivityGroupbooking.Edit(ctx, gbId, activityGroupbooking)
			if err != nil {
				return false, err
			}
		}

		// 取消参团记录
		activityGroupbookingHistory := &do.ActivityGroupbookingHistory{GbhId: gbhId, GbEnable: consts.ACTIVITY_GROUPBOOKING_FAIL}
		_, err = dao.ActivityGroupbookingHistory.Edit(ctx, gbhId, activityGroupbookingHistory)
		if err != nil {
			return false, err
		}
	}

	return true, err
}

// IfActivity 判断是否有活动条件限制
func (s *sOrder) IfActivity(ctx context.Context, orderId string) bool {
	orderInfo, err := dao.OrderInfo.Get(ctx, orderId)
	if err != nil {
		g.Log().Error(ctx, err)
		panic(err)
	}
	if orderInfo == nil {
		panic("订单不存在")
	}
	//if len(orderInfo.ActivityTypeId) > 0 {
	//	activityTypeId := gconv.SliceUint(gstr.Split(orderInfo.ActivityTypeId, ","))
	//
	//	if array.InArray(activityTypeId, consts.ACTIVITY_TYPE_GROUPBOOKING) {
	//		// 拼团是否可以审核
	//		b, _ := service.ActivityGroupbooking().CheckGroupbookingSuccess(ctx, orderId)
	//
	//		if !b {
	//			panic("拼团订单未完成！")
	//		}
	//	}
	//}

	return true
}

// GetOrderStatisticsInfo 根据用户id获取用户订单统计信息
func (s *sOrder) GetOrderStatisticsInfo(ctx context.Context, userId uint) (*model.OrderNumOutput, error) {
	orderNumOutput := &model.OrderNumOutput{}

	wg := sync.WaitGroup{}
	wg.Add(3)

	// 创建一个协程池，设置最大并发数为10
	//pool := grpool.New(10)

	// 提交一个任务到协程池中
	grpool.Add(ctx, func(ctx context.Context) {
		//已完成
		orderNumInput := &model.OrderNumInput{
			UserId:       userId,
			OrderStateId: consts.ORDER_STATE_FINISH,
			KindId:       consts.PRODUCT_KIND_ENTITY,
		}
		orderNumOutput.FinNumEntity = s.GetOrderNum(ctx, orderNumInput)

		orderNumInput.KindId = consts.PRODUCT_KIND_FUWU
		orderNumOutput.FinNumV = s.GetOrderNum(ctx, orderNumInput)

		// 取消订单数
		orderNumInput.OrderStateId = consts.ORDER_STATE_CANCEL
		orderNumInput.KindId = consts.PRODUCT_KIND_ENTITY
		orderNumOutput.CancelNumEntity = s.GetOrderNum(ctx, orderNumInput)

		orderNumInput.KindId = consts.PRODUCT_KIND_FUWU
		orderNumOutput.CancelNumV = s.GetOrderNum(ctx, orderNumInput)

		wg.Done()
	})

	grpool.Add(ctx, func(ctx context.Context) {
		// 任务函数
		orderNumInput := &model.OrderNumInput{
			UserId:       userId,
			OrderStateId: consts.ORDER_STATE_PICKING,
			KindId:       consts.PRODUCT_KIND_ENTITY,
		}
		orderPickingNum := s.GetOrderNum(ctx, orderNumInput)

		orderNumInput.OrderStateId = consts.ORDER_STATE_WAIT_SHIPPING
		orderShippingNum := s.GetOrderNum(ctx, orderNumInput)
		orderNumOutput.WaitShippingNumEntity = orderPickingNum + orderShippingNum

		orderNumInput.KindId = consts.PRODUCT_KIND_FUWU
		orderPickingNum = s.GetOrderNum(ctx, orderNumInput)

		orderNumInput.OrderStateId = consts.ORDER_STATE_WAIT_SHIPPING
		orderShippingNum = s.GetOrderNum(ctx, orderNumInput)
		orderNumOutput.WaitShippingNumV = orderPickingNum + orderShippingNum

		// 已发货货订单数
		orderNumInput.OrderStateId = consts.ORDER_STATE_SHIPPED
		orderNumInput.KindId = consts.PRODUCT_KIND_ENTITY
		orderNumOutput.ShipNumEntity = s.GetOrderNum(ctx, orderNumInput)

		orderNumInput.KindId = consts.PRODUCT_KIND_FUWU
		orderNumOutput.ShipNumV = s.GetOrderNum(ctx, orderNumInput)

		wg.Done()
	})

	grpool.Add(ctx, func(ctx context.Context) {
		// 任务函数

		orderNumInput := &model.OrderNumInput{
			UserId:       userId,
			OrderStateId: consts.ORDER_STATE_WAIT_PAY,
			KindId:       consts.PRODUCT_KIND_ENTITY,
		}
		orderNumOutput.WaitPayNumEntity = s.GetOrderNum(ctx, orderNumInput)

		orderNumInput.KindId = consts.PRODUCT_KIND_FUWU
		orderNumOutput.WaitPayNumV = s.GetOrderNum(ctx, orderNumInput)

		// 售后订单数
		returningNum, _ := dao.OrderReturn.Count(ctx, &do.OrderReturnListInput{
			Where: do.OrderReturn{
				BuyerUserId: userId,
				ReturnStateId: []uint{
					uint(consts.ReturnStateCustomerSubmit),
					uint(consts.ReturnStateAuditPass),
					uint(consts.ReturnStateAuditReject),
					uint(consts.ReturnStateCustomerCancel),
				}},
		})

		orderNumOutput.ReturningNum = int64(returningNum)

		wg.Done()
	})

	// 等待所有任务完成
	wg.Wait()

	return orderNumOutput, nil
}

// GetOrderNum 订单数量
func (s *sOrder) GetOrderNum(ctx context.Context, in *model.OrderNumInput) int64 {
	input := &do.OrderInfoListInput{Where: do.OrderInfo{}}

	if !g.IsEmpty(in.OrderStateId) {
		input.Where.OrderStateId = in.OrderStateId
	}
	if !g.IsEmpty(in.UserId) {
		input.Where.BuyerId = in.UserId
	}

	if !g.IsEmpty(in.KindId) {
		input.Where.KindId = in.KindId
	}

	if !g.IsEmpty(in.OrderStime) {
		ext := &ml.WhereExt{Column: dao.OrderInfo.Columns().CreateTime, Val: in.OrderStime, Symbol: ml.GE}
		input.BaseList.WhereExt = append(input.BaseList.WhereExt, ext)
	}

	if !g.IsEmpty(in.OrderEtime) {
		ext := &ml.WhereExt{Column: dao.OrderInfo.Columns().CreateTime, Val: in.OrderEtime, Symbol: ml.LE}
		input.BaseList.WhereExt = append(input.BaseList.WhereExt, ext)
	}

	num, _ := dao.OrderInfo.Count(ctx, input)

	return int64(num)
}

// BuyerAccountsPayableList 还款列表
func (s *sOrder) BuyerAccountsPayableList(ctx context.Context, in *model.BuyerAccountsPayableListInput,
) (out *model.BuyerAccountsPayableListOutput, err error) {
	out = &model.BuyerAccountsPayableListOutput{Page: in.Page, Size: in.Size}

	subQuery := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderId).
		Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT).
		Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
		Where(dao.OrderInfo.Columns().BuyerStoreId, in.StoreId).
		Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

	// 获取当前店铺的所有交易的店铺
	//err = dao.ConsumeTrade.Ctx(ctx).
	//	Fields(
	//		dao.ConsumeTrade.Columns().OrderId,
	//		dao.ConsumeTrade.Columns().BuyerStoreId,
	//		fmt.Sprintf("%s as %s", dao.ConsumeTrade.Columns().OrderPaymentAmount, "amount"),
	//		dao.ConsumeTrade.Columns().CreatedAt,
	//	).
	//	Where(dao.ConsumeTrade.Columns().TradePaidTime, 0).
	//	WhereIn(dao.ConsumeTrade.Columns().OrderId, subQuery).
	//	OrderDesc(dao.ConsumeTrade.Columns().CreatedAt).
	//	Page(in.Page, in.Size).
	//	ScanAndCount(&out.Items, &out.Records, false)

	//var orderDataList []*entity.OrderData
	//err = dao.OrderData.Ctx(ctx).WhereIn(dao.OrderData.Columns().OrderId, subQuery).
	//	WhereGT(dao.OrderData.Columns().RepayAmount, 0).Scan(&orderDataList)

	err = dao.OrderData.Ctx(ctx).
		Fields(
			"trade_order_data."+dao.OrderData.Columns().OrderId,
			"trade_order_info."+dao.OrderInfo.Columns().StoreId,
			fmt.Sprintf("%s as %s", dao.OrderData.Columns().RepayAmount, "amount"),
			"trade_order_data."+dao.OrderData.Columns().CreatedAt,
		).
		// 使用JOIN联结OrderInfo表
		InnerJoin("trade_order_info", "trade_order_data.order_id = trade_order_info.order_id").
		WhereGT(dao.OrderData.Columns().RepayAmount, 0).
		WhereIn(dao.OrderData.Columns().OrderId, subQuery).
		OrderDesc(dao.OrderData.Columns().CreatedAt).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)

	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	storeIds := gdb.ListItemValuesUnique(out.Items, "StoreId")
	err = dao.StoreBase.Ctx(ctx).
		WhereIn(dao.StoreBase.Columns().StoreId, storeIds).
		Limit(len(storeIds)).
		ScanList(&out.Items, "Store", "StoreId")

	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return
}
