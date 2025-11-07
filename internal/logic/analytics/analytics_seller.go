package analytics

import (
	"context"
	"fmt"

	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sAnalyticsForSeller struct{}

func init() {
	service.RegisterAnalyticsForSeller(NewAnalyticsForSeller())
}

func NewAnalyticsForSeller() *sAnalyticsForSeller {
	return &sAnalyticsForSeller{}
}

// StatOrderState 订单状态统计
func (s sAnalyticsForSeller) StatOrderState(ctx context.Context, in *model.SellerOrderStateStatInput) (out *model.SellerOrderStateStat, err error) {
	out = &model.SellerOrderStateStat{}

	m1 := dao.OrderInfo.Ctx(ctx).As("oi").
		WhereIn("oi."+dao.OrderInfo.Columns().StoreId, in.StoreId).
		Group("oi." + dao.OrderInfo.Columns().OrderStateId)
	if !service.BizCtx().HasAllResource(ctx) {
		m1 = m1.InnerJoin(dao.StoreEmployeeScope.Table(), "es", "es.scope_val = oi.buyer_store_id").
			Where("es."+dao.StoreEmployeeScope.Columns().UserId, service.BizCtx().GetUserId(ctx)).
			Where("es."+dao.StoreEmployeeScope.Columns().StoreId, service.BizCtx().GetStoreId(ctx))
	}
	type stat struct {
		State      uint   `json:"state"`
		Key        string `json:"key"`
		OrderCount int64  `json:"order_count"`
	}
	var orderStateList []stat
	errState := m1.Fields("oi.order_state_id as state, count(1) as order_count").Scan(&orderStateList)

	if errState != nil {
		return out, errState
	}

	for _, state := range orderStateList {
		switch state.State {
		case consts.ORDER_STATE_WAIT_PAY:
			out.WaitPay += state.OrderCount
		case consts.ORDER_STATE_WAIT_REVIEW:
			out.WaitReview += state.OrderCount
		case consts.ORDER_STATE_WAIT_FINANCE_REVIEW:
			out.WaitFinanceReview += state.OrderCount
		case consts.ORDER_STATE_PICKING:
			out.Picking += state.OrderCount
		case consts.ORDER_STATE_WAIT_SHIPPING:
			out.WaitShipping += state.OrderCount
		case consts.ORDER_STATE_SHIPPED:
			out.Shipped += state.OrderCount
		case consts.ORDER_STATE_FINISH:
			out.Finish += state.OrderCount
		case consts.ORDER_STATE_CANCEL:
			out.Cancel += state.OrderCount
		}
	}
	setup, errSetup := service.StoreSetup().Get(ctx, service.BizCtx().GetStoreId(ctx))
	if errSetup != nil {
		return nil, errSetup
	}
	expired := 72
	willExpired := 24
	if setup != nil {
		expired = setup.ShippedExpired
		willExpired = setup.ShippedWillExpired
	}

	var expiredList []stat
	sql := fmt.Sprintf(`SELECT key,count(1) as order_count FROM(
			SELECT CASE WHEN  oi.payment_time < now( ) - INTERVAL '%d hours' THEN 'expired' 
			WHEN oi.payment_time < now( ) - INTERVAL '%d hours' AND oi.payment_time >= now( ) - INTERVAL '%d hours' THEN
			'will_expired' ELSE 'ss'  END AS key  FROM trade_order_info as oi 
			WHERE  oi.order_state_id IN ( 2020, 2030 ) and oi.store_id = %d
        )  as q GROUP BY key`,
		expired,
		willExpired,
		expired,
		in.StoreId,
	)
	if !service.BizCtx().HasAllResource(ctx) {
		sql = fmt.Sprintf(`SELECT key,count(1) as order_count FROM(
			SELECT CASE WHEN  oi.payment_time < now( ) - INTERVAL '%d hours' THEN 'expired' 
			WHEN oi.payment_time < now( ) - INTERVAL '%d hours' AND oi.payment_time >= now( ) - INTERVAL '%d hours' THEN
			'will_expired' ELSE 'ss'  END AS key  FROM trade_order_info as oi 
			inner join shop_store_employee_scope as es on oi.buyer_store_id = es.scope_val 
			WHERE  oi.order_state_id IN ( 2020, 2030 ) and oi.store_id = %d and es.user_id = %d and es.store_id = %d
        )  as q GROUP BY key`,
			expired,
			willExpired,
			expired,
			in.StoreId,
			service.BizCtx().GetUserId(ctx),
			service.BizCtx().GetStoreId(ctx),
		)
	}
	errState2 := dao.OrderInfo.DB().Ctx(ctx).Raw(sql).Scan(&expiredList)
	if errState2 != nil {
		return out, errState2
	}
	for _, state := range expiredList {
		switch state.Key {
		case "expired":
			out.ShippingExpired += state.OrderCount
		case "will_expired":
			out.ShippingWillExpired += state.OrderCount
		}
	}

	var returnStateList []stat
	m3 := dao.OrderBase.Ctx(ctx).As("ob").
		WhereIn("ob."+dao.OrderBase.Columns().StoreId, in.StoreId).
		Group("ob." + dao.OrderBase.Columns().ReturnStateId)
	if !service.BizCtx().HasAllResource(ctx) {
		m3 = m3.InnerJoin(dao.StoreEmployeeScope.Table(), "es", "es.scope_val = ob.buyer_store_id").
			Where("es."+dao.StoreEmployeeScope.Columns().UserId, service.BizCtx().GetUserId(ctx)).
			Where("es."+dao.StoreEmployeeScope.Columns().StoreId, service.BizCtx().GetStoreId(ctx))
	}
	errState3 := m3.Fields("return_state_id as state, count(1) as order_count").Scan(&returnStateList)

	if errState3 != nil {
		return out, errState3
	}

	for _, state := range returnStateList {
		switch model.OrderReturnStateEnum(state.State) {
		case consts.ReturnStateApplying:
			out.ReturnApply += state.OrderCount
		case consts.ReturnStateSuccess:
			out.ReturnSuccess += state.OrderCount
		case consts.ReturnStateClose:
			out.ReturnClose += state.OrderCount
		}
	}

	return out, nil
}
