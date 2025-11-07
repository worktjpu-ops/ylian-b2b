package trade

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/shopspring/decimal"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type SellerOrderInfoLogic struct {
	setup *entity.StoreSetup
}

type SellerOrderListLogic struct {
	SellerOrderInfoLogic
}
type SellerOrderExportListLogic struct {
	SellerOrderInfoLogic
}
type SellerOrderPickExportListLogic struct {
	SellerOrderInfoLogic
}

func NewSellerOrderPickExportListLogic() *SellerOrderPickExportListLogic {
	return &SellerOrderPickExportListLogic{}
}

func NewSellerOrderExportListLogic() *SellerOrderExportListLogic {
	return &SellerOrderExportListLogic{}
}

func NewSellerOrderListLogic() *SellerOrderListLogic {
	return &SellerOrderListLogic{}
}

func (s *SellerOrderInfoLogic) buildOrderQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if in.BuyerStoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.EQ,
		})
	}
	if in.StoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(in.OrderId) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderId,
			Val:    in.OrderId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if !g.IsEmpty(in.OrderStateId) {
		orderStateId := make([]uint, 0, len(in.OrderStateId))
		for i := range in.OrderStateId {
			if in.OrderStateId[i] == consts.ORDER_STATE_WAIT_SHIPPING || in.OrderStateId[i] == consts.ORDER_STATE_PICKING {
				orderStateId = append(orderStateId, consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING)
			} else {
				orderStateId = append(orderStateId, in.OrderStateId[i])
			}
		}
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderStateId,
			Val:    in.OrderStateId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.OrderIsOut) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderIsOut,
			Val:    in.OrderIsOut,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.OrderIsShipped) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderIsShipped,
			Val:    in.OrderIsShipped,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.ReturnStateId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "ob." + dao.OrderBase.Columns().ReturnStateId,
			Val:    in.ReturnStateId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.SaleManId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "ob." + dao.OrderBase.Columns().EmployeeId,
			Val:    in.SaleManId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.OrderCreatorId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "ob." + dao.OrderBase.Columns().SellerId,
			Val:    in.OrderCreatorId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.PaymentTypeId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().PaymentTypeId,
			Val:    in.PaymentTypeId,
			Symbol: ml.IN,
		})
	}

	if !g.IsEmpty(in.OrderType) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderType,
			Val:    in.OrderType,
			Symbol: ml.EQ,
		})
	}

	if in.Search != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("oi."+dao.OrderInfo.Columns().OrderId, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("oi."+dao.OrderInfo.Columns().OrderTitle, "%"+in.Search+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}

	expired := 72
	willExpired := 24
	if s.setup != nil {
		expired = s.setup.ShippedExpired
		willExpired = s.setup.ShippedWillExpired
	}
	if in.Tag == "ShippingWillExpired" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					Where(
						q.Builder().WhereIn("oi."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING}),
					).
					Where(
						q.Builder().Wheref("oi.payment_time<now()-INTERVAL '%d hours'", willExpired),
					).
					Where(
						q.Builder().Wheref("oi.payment_time>=now()-INTERVAL '%d hours'", expired),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	} else if in.Tag == "ShippingExpired" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					Where(
						q.Builder().WhereIn("oi."+dao.OrderInfo.Columns().OrderStateId, []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING}),
					).
					Where(
						q.Builder().Wheref("oi.payment_time <= now()-INTERVAL '%d hours'", expired),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
}
func (s *SellerOrderInfoLogic) buildNoteQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if in.IsBNote == 1 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().BNoteNum,
			Val:    0,
			Symbol: ml.GT,
		})
	}
	if in.IsBNote == 2 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().BNoteNum,
			Val:    0,
			Symbol: ml.EQ,
		})
	}
	if in.IsSNote == 1 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().SNoteNum,
			Val:    0,
			Symbol: ml.GT,
		})
	}
	if in.IsSNote == 2 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().SNoteNum,
			Val:    0,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.SearchBNote) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					Where(
						q.Builder().WhereLike("nb."+dao.OrderNote.Columns().Note, "%"+in.SearchBNote+"%"),
					).
					Where(
						q.Builder().Where("nb."+dao.OrderNote.Columns().NoteType, consts.NoteTypeOrderMsg),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if !g.IsEmpty(in.SearchSNote) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					Where(
						q.Builder().WhereLike("ns."+dao.OrderNote.Columns().Note, "%"+in.SearchSNote+"%"),
					).
					Where(
						q.Builder().Where("ns."+dao.OrderNote.Columns().NoteType, consts.NoteTypeOrderRemark),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
}
func (s *SellerOrderInfoLogic) buildLogisticQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if !g.IsEmpty(in.DeliveryTypeId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "ol." + dao.OrderLogistics.Columns().DeliveryTypeId,
			Val:    in.DeliveryTypeId,
			Symbol: ml.IN,
		})
		//req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		//	Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
		//		subReturn := dao.OrderLogistics.Ctx(ctx).
		//			Fields(dao.OrderLogistics.Columns().OrderId).
		//			Where(dao.OrderLogistics.Columns().DeliveryTypeId, in.DeliveryTypeId).
		//			Limit(1000)
		//		m := q.Builder().WhereIn("oi."+dao.OrderInfo.Columns().OrderId, subReturn)
		//
		//		return q.Where(m)
		//	}),
		//	Symbol: ml.FIND_Func,
		//})
	}

	if in.SearchExpressNum != "" {
		//req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		//	Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
		//		subReturn := dao.OrderLogistics.Ctx(ctx).
		//			Fields(dao.OrderLogistics.Columns().OrderId).
		//			WhereLike(dao.OrderLogistics.Columns().ExpressNum, "%"+in.Search+"%").
		//			Limit(1000)
		//		m := q.Builder().WhereIn("oi."+dao.OrderInfo.Columns().OrderId, subReturn)
		//
		//		return q.Where(m)
		//	}),
		//	Symbol: ml.FIND_Func,
		//})
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("ol."+dao.OrderLogistics.Columns().ExpressNum, "%"+in.SearchExpressNum+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
}
func (s *SellerOrderInfoLogic) buildDeliveryAddressQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if in.SearchDeliveryAddress != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("od."+dao.OrderDeliveryAddress.Columns().DaName, "%"+in.SearchDeliveryAddress+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("od."+dao.OrderDeliveryAddress.Columns().DaMobile, "%"+in.SearchDeliveryAddress+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("od."+dao.OrderDeliveryAddress.Columns().DaProvince, "%"+in.SearchDeliveryAddress+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("od."+dao.OrderDeliveryAddress.Columns().DaCity, "%"+in.SearchDeliveryAddress+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("od."+dao.OrderDeliveryAddress.Columns().DaCounty, "%"+in.SearchDeliveryAddress+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("od."+dao.OrderDeliveryAddress.Columns().DaAddress, "%"+in.SearchDeliveryAddress+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
}
func (s *SellerOrderInfoLogic) buildBuyerStoreQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if in.SearchBuyerStore != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.SearchBuyerStore+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("si."+dao.StoreInfo.Columns().StoreNumber, "%"+in.SearchBuyerStore+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyContacter, "%"+in.SearchBuyerStore+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("si."+dao.StoreInfo.Columns().CompanyPhone, "%"+in.SearchBuyerStore+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
}
func (s *SellerOrderInfoLogic) buildSkuQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if in.SearchSku != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemName, "%"+in.SearchSku+"%"),
					).
					WhereOr(
						q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemNumber, "%"+in.SearchSku+"%"),
					)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
}
func (s *SellerOrderInfoLogic) buildWareHouseQuery(ctx context.Context, in *model.SellerOrderListInput, req *do.OrderInfoListInput) {
	if !g.IsEmpty(in.ShipWareHouseId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "sbi." + dao.StockBillItem.Columns().WarehouseId,
			Val:    in.ShipWareHouseId,
			Symbol: ml.IN,
		})
		// input.BillTypeId = consts.BillTypeOut
		//input.TransportTypeId = consts.StockOutSale
		//req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		//	Column: "sbi." + dao.StockBillItem.Columns().BillTypeId,
		//	Val:    consts.BillTypeOut,
		//	Symbol: ml.EQ,
		//})
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "sbi." + dao.StockBillItem.Columns().TransportTypeId,
			Val:    consts.StockOutSale,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.WareHouseId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "wi." + dao.WarehouseItem.Columns().WarehouseId,
			Val:    in.WareHouseId,
			Symbol: ml.IN,
		})
	}
}
func (s *SellerOrderInfoLogic) BuildQuery(ctx context.Context, in *model.SellerOrderListInput) *do.OrderInfoListInput {
	//修正 待配货和代发货 为同一种状态查询
	req := &do.OrderInfoListInput{
		BaseList: in.BaseList,
	}
	s.buildOrderQuery(ctx, in, req)

	s.buildLogisticQuery(ctx, in, req)

	s.buildDeliveryAddressQuery(ctx, in, req)

	s.buildBuyerStoreQuery(ctx, in, req)

	s.buildSkuQuery(ctx, in, req)

	s.buildNoteQuery(ctx, in, req)

	s.buildWareHouseQuery(ctx, in, req)

	if in.Sidx == "created_at" {
		req.Sidx = "oi." + req.Sidx
	} else if in.Sidx == "review_at" { // 未支付排序
		req.Sidx = "oi." + "review_at"
	} else if in.Sidx == "finance_review_at" { // 未支付排序
		req.Sidx = "oi." + "finance_review_at"
	} else if in.Sidx == "unpaid_duration" { // 未支付排序
		req.Sidx = "unpaid_duration"
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderStateId,
			Val:    consts.ORDER_STATE_WAIT_PAY,
			Symbol: ml.EQ,
		})
	} else if in.Sidx == "unshipped_duration" { // 未发货排序
		req.Sidx = "unshipped_duration"
		//req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		//	Column: "oi." + dao.OrderInfo.Columns().OrderStateId,
		//	Val:    []uint{consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING},
		//	Symbol: ml.IN,
		//})
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderInfo.Columns().OrderIsShipped,
			Val:    consts.ORDER_SHIPPED_STATE_NO,
			Symbol: ml.EQ,
		})
	}

	return req
}

// BuildModel 分页读取
func (s *SellerOrderInfoLogic) BuildModel(ctx context.Context, p *model.SellerOrderListInput, in *do.OrderInfoListInput) *gdb.Model {
	m := dao.OrderInfo.Ctx(ctx).As("oi")
	if !service.BizCtx().HasAllResource(ctx) {
		m = m.InnerJoin(dao.StoreEmployeeScope.Table(), "es", "es.scope_val = oi.buyer_store_id").
			Where("es."+dao.StoreEmployeeScope.Columns().UserId, service.BizCtx().GetUserId(ctx)).
			Where("es."+dao.StoreEmployeeScope.Columns().StoreId, service.BizCtx().GetStoreId(ctx))
	}
	if !g.IsEmpty(p.ReturnStateId) || !g.IsEmpty(p.OrderCreatorId) || !g.IsEmpty(p.SaleManId) {
		m = m.InnerJoin(dao.OrderBase.Table(), "ob", "oi.order_id = ob.order_id")
	}
	if !g.IsEmpty(p.SearchBuyerStore) {
		m = m.InnerJoin(dao.StoreBase.Table(), "sb", "oi.buyer_store_id = sb.store_id").
			InnerJoin(dao.StoreInfo.Table(), "si", "oi.buyer_store_id = si.store_id")
	}
	if !g.IsEmpty(p.SearchDeliveryAddress) {
		m = m.InnerJoin(dao.OrderDeliveryAddress.Table(), "od", "oi.order_id = od.order_id")
	}

	if !g.IsEmpty(p.DeliveryTypeId) || !g.IsEmpty(p.SearchExpressNum) {
		m = m.InnerJoin(dao.OrderLogistics.Table(), "ol", "oi.order_id = ol.order_id")
	}
	if !g.IsEmpty(p.SearchSNote) {
		m = m.InnerJoin(dao.OrderNote.Table(), "ns", "oi.order_id = ns.order_id")
	}
	if !g.IsEmpty(p.SearchBNote) {
		m = m.InnerJoin(dao.OrderNote.Table(), "nb", "oi.order_id = nb.order_id")
	}
	if !g.IsEmpty(p.ShipWareHouseId) || !g.IsEmpty(p.WareHouseId) || !g.IsEmpty(p.SearchSku) {
		m = m.InnerJoin(dao.OrderItem.Table(), "oii", "oi.order_id=oii.order_id")

		if !g.IsEmpty(p.ShipWareHouseId) {
			m = m.InnerJoin(dao.StockBillItem.Table(), "sbi", "oii.order_item_id = sbi.order_item_id and sbi.order_id = oi.order_id")
		}
		if !g.IsEmpty(p.WareHouseId) {
			m = m.InnerJoin(dao.WarehouseItem.Table(), "wi", "oii.item_id = wi.item_id")
			having1 := ""
			if !g.IsEmpty(p.WhIsShipped) {
				m = m.LeftJoin(dao.OrderLogisticsItem.Table(), "li", "li.order_item_id = oii.order_item_id")
				if p.WhIsShipped == consts.ORDER_SHIPPED_STATE_NO {
					having1 = "COUNT ( li.logistics_item_id ) = 0"
				}
				if p.WhIsShipped == consts.ORDER_SHIPPED_STATE_PART || p.WhIsShipped == consts.ORDER_SHIPPED_STATE_YES {
					having1 = "COUNT ( li.logistics_item_id ) > 0"

					m1 := dao.OrderItem.Ctx(ctx).As("oii").
						LeftJoin(dao.OrderLogisticsItem.Table(), "li", "li.order_item_id = oii.order_item_id").
						Wheref("oii."+dao.OrderItem.Columns().ItemId+" = any(?)",
							dao.WarehouseItem.Ctx(ctx).
								Fields(dao.WarehouseItem.Columns().ItemId).
								Where(dao.WarehouseItem.Columns().WarehouseId, p.WareHouseId),
						).
						Group("oii.order_item_id").
						Fields("oii.order_id,oii.order_item_id ,SUM ( li.quantity ) as q1 ,oii.order_item_quantity as q2")
					if p.WhIsShipped == consts.ORDER_SHIPPED_STATE_PART {
						m = m.WhereIn("oi."+dao.OrderInfo.Columns().OrderId, g.Model("? as a", m1).
							Group("order_id").Having("sum(q1)>0 and sum(q1)<sum(q2)").Fields("order_id"),
						)
					}
					if p.WhIsShipped == consts.ORDER_SHIPPED_STATE_YES {
						m = m.WhereIn("oi."+dao.OrderInfo.Columns().OrderId, g.Model("? as a", m1).
							Group("order_id").Having("sum(q1)>0 and sum(q1)=sum(q2)").Fields("order_id"),
						)
					}
				}
				m = m.Having(having1)
			}
			having2 := ""
			if !g.IsEmpty(p.WhIsOut) {
				m = m.LeftJoin(dao.StockBillItem.Table(), "bi", "bi.order_item_id = oii.order_item_id")
				if p.WhIsOut == consts.ORDER_PICKING_STATE_NO {
					having2 = "COUNT ( bi.stock_bill_item_id ) = 0"
				}
				if p.WhIsOut == consts.ORDER_PICKING_STATE_PART || p.WhIsOut == consts.ORDER_PICKING_STATE_YES {
					having2 = "COUNT ( bi.stock_bill_item_id ) > 0"
					m2 := dao.OrderItem.Ctx(ctx).As("oii").
						LeftJoin(dao.StockBillItem.Table(), "bi", "bi.order_item_id = oii.order_item_id").
						Wheref("oii."+dao.OrderItem.Columns().ItemId+" = any(?)",
							dao.WarehouseItem.Ctx(ctx).
								Fields(dao.WarehouseItem.Columns().ItemId).
								Where(dao.WarehouseItem.Columns().WarehouseId, p.WareHouseId),
						).
						Group("oii.order_item_id").
						Fields("oii.order_id,oii.order_item_id ,SUM ( bi.bill_item_quantity ) as q1 ,oii.order_item_quantity as q2")

					if p.WhIsOut == consts.ORDER_PICKING_STATE_PART {
						m = m.WhereIn("oi."+dao.OrderInfo.Columns().OrderId, g.Model("? as a", m2).
							Group("order_id").Having("sum(q1)>0 and sum(q1)<sum(q2)").Fields("order_id"),
						)
					}
					if p.WhIsOut == consts.ORDER_PICKING_STATE_YES {
						m = m.WhereIn("oi."+dao.OrderInfo.Columns().OrderId, g.Model("? as a", m2).
							Group("order_id").Having("sum(q1)>0 and sum(q1)=sum(q2)").Fields("order_id"),
						)
					}
				}
				m = m.Having(having2)
				if !g.IsEmpty(having1) {
					m = m.Having(fmt.Sprintf("(%s) and (%s)", having1, having2))
				}
			}
		}
		if !g.IsEmpty(p.SearchSku) {
			m = m.InnerJoin(dao.ProductItem.Table(), "pi", "oii.item_id = pi.item_id")
		}
	}
	// 订单1:n关联
	if !g.IsEmpty(p.DeliveryTypeId) || !g.IsEmpty(p.SearchExpressNum) ||
		!g.IsEmpty(p.ShipWareHouseId) || !g.IsEmpty(p.WareHouseId) || !g.IsEmpty(p.SearchSku) ||
		!g.IsEmpty(p.SearchBNote) || !g.IsEmpty(p.SearchSNote) {
		m = m.Group("oi.order_id")
	}
	m = m.Where(in.Where).OmitNil()
	m = ml.BuildWhere(m, in.WhereLike, in.WhereExt)

	return m
}
func (s *SellerOrderInfoLogic) BuildFields(ctx context.Context, in *do.OrderInfoListInput, query *gdb.Model) *gdb.Model {
	if in.Sidx == "unpaid_duration" {
		query = query.Fields("oi.*,CURRENT_TIMESTAMP-oi.created_at as unpaid_duration")
	} else if in.Sidx == "unshipped_duration" {
		query = query.Fields("oi.*,CURRENT_TIMESTAMP-oi.payment_time as unshipped_duration")
	} else {
		query = query.Fields("oi.*")
	}
	return query
}

// List 分页读取
func (s *SellerOrderListLogic) list(ctx context.Context, p *model.SellerOrderListInput) (out *do.OrderInfoListOutput, err error) {
	in := s.BuildQuery(ctx, p)
	query := s.BuildModel(ctx, p, in)

	out = &do.OrderInfoListOutput{
		Items: make([]*entity.OrderInfo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}
	// 分页
	query = s.BuildFields(ctx, in, query).Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// Do H5订单列表
func (s *SellerOrderListLogic) Do(ctx context.Context, in *model.SellerOrderListInput) (out *model.SellerOrderListOutput, err error) {
	setup, errSetup := service.StoreSetup().Get(ctx, service.BizCtx().GetStoreId(ctx))
	if errSetup != nil {
		return nil, errSetup
	}
	s.setup = setup

	orderInfoList, errOrderInfo := s.list(ctx, in)
	if errOrderInfo != nil {
		return nil, errOrderInfo
	}

	if errScan := gconv.Scan(orderInfoList, &out); errScan != nil {
		return nil, errScan
	}

	if len(out.Items) == 0 {
		return out, nil
	}
	// 查询订单Id列表
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}

	// 补全商品基础表信息
	orderDataList, errOrderData := service.OrderData().Gets(ctx, orderIds)
	if errOrderData != nil {
		return nil, errOrderData
	}
	orderDataMp := make(map[string]*entity.OrderData)
	for i := range orderDataList {
		orderDataMp[orderDataList[i].OrderId] = orderDataList[i]
	}
	orderBaseList, errOrderBase := service.OrderBase().Gets(ctx, orderIds)
	if errOrderBase != nil {
		return nil, errOrderBase
	}
	orderBaseMp := make(map[string]*entity.OrderBase)
	for i := range orderBaseList {
		orderBaseMp[orderBaseList[i].OrderId] = orderBaseList[i]
	}

	// 读取订单商品
	orderItem, errOrderItem := service.OrderItem().FindForSellerVo(ctx, &model.SellerOrderItemInput{OrderId: orderIds})
	if errOrderItem != nil {
		return nil, errOrderItem
	}
	orderItemMap := make(map[string][]*model.SellerOrderItemVo)
	for _, item := range orderItem {
		orderItemMap[item.OrderId] = append(orderItemMap[item.OrderId], item)
	}
	// 获取店铺信息
	if err := s.injectStore(ctx, out); err != nil {
		return nil, err
	}

	// 获取付款信息
	if err := s.injectConsumeTrade(ctx, out); err != nil {
		return nil, err
	}
	// 获取配送地址
	if err := s.injectDeliveryAddress(ctx, out); err != nil {
		return nil, err
	}

	if err := s.injectWarehouse(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectOrderNode(ctx, out); err != nil {
		return nil, err
	}
	for _, vo := range out.Items {
		if errScan := gconv.Scan(vo.StateProcess, &vo.StateProcessVo); errScan != nil {
			return nil, errScan
		}

		if _, ok := orderBaseMp[vo.OrderId]; ok {
			vo.OrderProductAmount = orderBaseMp[vo.OrderId].OrderProductAmount
			vo.OrderPaymentAmount = orderBaseMp[vo.OrderId].OrderPaymentAmount
			vo.ReturnStateId = orderBaseMp[vo.OrderId].ReturnStateId
			vo.SellerId = orderBaseMp[vo.OrderId].SellerId
			vo.EmployeeId = orderBaseMp[vo.OrderId].EmployeeId
			vo.BuyerId = orderBaseMp[vo.OrderId].BuyerId
		}
		if _, ok := orderDataMp[vo.OrderId]; ok {
			vo.OrderReturnStatus = orderDataMp[vo.OrderId].OrderReturnStatus
			vo.OrderRefundStatus = orderDataMp[vo.OrderId].OrderRefundStatus
			vo.OrderShippingFee = orderDataMp[vo.OrderId].OrderShippingFee
		}
		vo.Items = make([]*model.SellerOrderItemVo, 0)
		if _, ok := orderItemMap[vo.OrderId]; ok {
			vo.Items = orderItemMap[vo.OrderId]
		}
	}
	if err := s.injectUserInfo(ctx, out); err != nil {
		return nil, err
	}

	// 订单倒计时
	if err := s.injectRemainPayTime(ctx, out); err != nil {
		return nil, err
	}
	return out, err
}

// injectRemainPayTime 订单倒计时
func (s *SellerOrderListLogic) injectRemainPayTime(ctx context.Context, out *model.SellerOrderListOutput) error {
	// 订单倒计时
	showCancelTime := service.ConfigBase().GetBool(ctx, "show_cancel_time", false)
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	for _, vo := range out.Items {
		if showCancelTime && orderAutoCancelTime > 0 && vo.OrderStateId == consts.ORDER_STATE_WAIT_PAY {
			orderTime := vo.CreatedAt
			orderTime = orderTime.Add(orderAutoCancelTime)
			n := time.Now()
			o := time.Date(
				orderTime.Year(),
				time.Month(orderTime.Month()),
				orderTime.Day(),
				orderTime.Hour(),
				orderTime.Minute(),
				orderTime.Second(),
				orderTime.Nanosecond(),
				n.Location(),
			)
			vo.RemainPayTime = o.Unix() - n.Unix()
		}
	}
	return nil
}

// injectConsumeTrade 获取付款信息
func (s *SellerOrderListLogic) injectConsumeTrade(ctx context.Context, out *model.SellerOrderListOutput) error {
	// 查询订单Id列表
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}
	//ConsumeTrade
	consumeTrades, errConsumeTrade := service.ConsumeTrade().Find(ctx, &model.ConsumeTradeListInput{Where: do.ConsumeTrade{OrderId: orderIds}})
	if errConsumeTrade != nil {
		return errConsumeTrade
	}
	consumeTradeMap := make(map[string]*entity.ConsumeTrade)
	for i := range consumeTrades {
		consumeTradeMap[consumeTrades[i].OrderId] = consumeTrades[i]
	}
	for _, vo := range out.Items {
		if _, ok := consumeTradeMap[vo.OrderId]; ok {
			vo.TradePaymentAmount = consumeTradeMap[vo.OrderId].TradePaymentAmount
		} else {
			return gerror.New("订单商品信息不存在")
		}
	}

	return nil
}

// injectInvoiceFlag 获取发票
//func (s *SellerOrderListLogic) injectInvoiceFlag(ctx context.Context, out *model.SellerOrderListOutput) error {
//	// 查询订单Id列表
//	orderIds := make([]string, 0, len(out.Items))
//	for i := range out.Items {
//		orderIds = append(orderIds, out.Items[i].OrderId)
//	}
//	// 判断是否有订单Id
//	orderInvoiceList, errOrderInvoice := dao.OrderInvoice.FindKeyMap(ctx, dao.OrderInvoice.Columns().OrderId, &do.OrderInvoiceListInput{
//		Where: do.OrderInvoice{OrderId: orderIds},
//	})
//	if errOrderInvoice != nil {
//		return errOrderInvoice
//	}
//
//	for _, vo := range out.Items {
//		for m := range orderInvoiceList {
//			if orderInvoiceList[m].String() == vo.OrderId {
//				vo.InvoiceFlag = true
//			}
//		}
//	}
//
//	return nil
//}

// injectStore 获取店铺信息
func (s *SellerOrderListLogic) injectStore(ctx context.Context, out *model.SellerOrderListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].BuyerStoreId, out.Items[i].StoreId)
	}

	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}

	for _, vo := range out.Items {
		if _, ok := storeBaseMap[vo.StoreId]; ok {
			vo.SellerStore = storeBaseMap[vo.StoreId]
		} else {
			return gerror.New("订单商品信息不存在")
		}
		if _, ok := storeBaseMap[vo.BuyerStoreId]; ok {
			vo.BuyerStore = storeBaseMap[vo.BuyerStoreId]
		} else {
			return gerror.New("订单商品信息不存在")
		}
	}

	return nil
}

// injectDeliveryAddress 获取配送地址
func (s *SellerOrderListLogic) injectDeliveryAddress(ctx context.Context, out *model.SellerOrderListOutput) error {
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}

	//配送地址
	orderDeliveryAddress, errOrderDeliveryAddress := dao.OrderDeliveryAddress.Gets(ctx, orderIds)
	if errOrderDeliveryAddress != nil {
		return errOrderDeliveryAddress
	}

	for _, vo := range out.Items {
		for _, d := range orderDeliveryAddress {
			if d.OrderId == vo.OrderId {
				vo.Delivery = d
			}
		}
	}

	return nil
}

// injectWarehouse 获取仓库信息
func (s *SellerOrderListLogic) injectWarehouse(ctx context.Context, out *model.SellerOrderListOutput) error {
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}
	type tmp struct {
		OrderId string `json:"order_id"`
		entity.WarehouseBase
	}
	res := make([]*tmp, 0)
	//配送地址
	err := dao.OrderItem.Ctx(ctx).As("oi").
		InnerJoin(dao.WarehouseItem.Table(), "wi", "oi.item_id = wi.item_id").
		InnerJoin(dao.WarehouseBase.Table(), "wb", "wb.id = wi.warehouse_id").
		Where("wb."+dao.WarehouseBase.Columns().StoreId, service.BizCtx().GetStoreId(ctx)).
		WhereIn("oi."+dao.OrderItem.Columns().OrderId, orderIds).
		Group("oi.order_id,wb.id").
		OrderDesc("wb.is_default").OrderAsc("wb.id").
		Fields("oi.order_id,wb.id,(array_agg(wb.name))[1] as name").Scan(&res)
	if err != nil {
		return err
	}
	mp := make(map[string][]*entity.WarehouseBase)
	for _, v := range res {
		mp[v.OrderId] = append(mp[v.OrderId], &v.WarehouseBase)
	}

	for _, vo := range out.Items {
		if _, ok := mp[vo.OrderId]; ok {
			vo.Warehouses = mp[vo.OrderId]
		}
	}

	return nil
}

// injectOrderNode 获取留言备注
func (s *SellerOrderListLogic) injectOrderNode(ctx context.Context, out *model.SellerOrderListOutput) error {
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}

	//配送地址
	orderNote, errOrderNote := dao.OrderNote.Find(ctx, &do.OrderNoteListInput{
		Where: do.OrderNote{
			ObjId: orderIds,
		},
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.OrderNote.Columns().CreatedAt,
		},
	})
	if errOrderNote != nil {
		return errOrderNote
	}

	for _, vo := range out.Items {
		vo.Message = make([]*entity.OrderNote, 0)
		vo.Remark = make([]*entity.OrderNote, 0)
		for _, n := range orderNote {
			if n.ObjId == vo.OrderId {
				if model.NoteTypeEnum(n.NoteType) == consts.NoteTypeOrderMsg {
					vo.Message = append(vo.Message, n)
				} else {
					vo.Remark = append(vo.Remark, n)
				}
			}
		}
	}

	return nil
}

// injectUserInfo 获取用户信息
func (s *SellerOrderListLogic) injectUserInfo(ctx context.Context, out *model.SellerOrderListOutput) error {
	err := dao.UserInfo.Ctx(ctx).Where(dao.UserInfo.Columns().UserId, gdb.ListItemValuesUnique(out.Items, "SellerId")).
		ScanList(&out.Items, "Seller", "UserId:SellerId")
	if err != nil {
		return err
	}
	// 买家用户信息
	err = dao.UserInfo.Ctx(ctx).Where(dao.UserInfo.Columns().UserId, gdb.ListItemValuesUnique(out.Items, "BuyerId")).
		ScanList(&out.Items, "Buyer", "UserId:BuyerId")
	if err != nil {
		return err
	}
	err = dao.UserInfo.Ctx(ctx).Where(dao.UserInfo.Columns().UserId, gdb.ListItemValuesUnique(out.Items, "EmployeeId")).
		ScanList(&out.Items, "Employee", "UserId:EmployeeId")
	if err != nil {
		return err
	}
	return nil
}

// List 分页读取
func (s *SellerOrderExportListLogic) list(ctx context.Context, p *model.SellerOrderListInput) (out []*entity.OrderInfo, err error) {
	in := s.BuildQuery(ctx, p)
	query := s.BuildModel(ctx, p, in)

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}
	// 分页
	query = s.BuildFields(ctx, in, query).Page(1, 10000)

	out = make([]*entity.OrderInfo, 0)
	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// Do H5订单列表
func (s *SellerOrderExportListLogic) Do(ctx context.Context, in *model.SellerOrderListInput) (out []*model.SellerOrderExportVo, err error) {
	setup, errSetup := service.StoreSetup().Get(ctx, service.BizCtx().GetStoreId(ctx))
	if errSetup != nil {
		return nil, errSetup
	}
	s.setup = setup

	orderInfoList, errOrderInfo := s.list(ctx, in)
	if errOrderInfo != nil {
		return nil, errOrderInfo
	}

	if errScan := gconv.Scan(orderInfoList, &out); errScan != nil {
		return nil, errScan
	}

	if len(out) == 0 {
		return out, nil
	}
	// 查询订单Id列表
	orderIds := make([]string, 0, len(out))
	for i := range out {
		orderIds = append(orderIds, out[i].OrderId)
	}

	orderBaseList, errOrderBase := service.OrderBase().Gets(ctx, orderIds)
	if errOrderBase != nil {
		return nil, errOrderBase
	}
	orderBaseMp := make(map[string]*entity.OrderBase)
	for i := range orderBaseList {
		orderBaseMp[orderBaseList[i].OrderId] = orderBaseList[i]
	}
	// 读取订单商品
	orderItem, errOrderItem := service.OrderItem().FindForSellerVo(ctx, &model.SellerOrderItemInput{OrderId: orderIds})
	if errOrderItem != nil {
		return nil, errOrderItem
	}
	orderItemMap := make(map[string][]*model.SellerOrderItemVo)
	for _, item := range orderItem {
		orderItemMap[item.OrderId] = append(orderItemMap[item.OrderId], item)
	}
	for _, vo := range out {
		vo.Items = make([]*model.SellerOrderItemVo, 0)
		if _, ok := orderBaseMp[vo.OrderId]; ok {
			vo.OrderBase = orderBaseMp[vo.OrderId]
		}
		if _, ok := orderItemMap[vo.OrderId]; ok {
			vo.Items = orderItemMap[vo.OrderId]
		}
	}
	// 获取店铺信息
	if err := s.injectStore(ctx, out); err != nil {
		return nil, err
	}

	// 获取配送地址
	if err := s.injectDeliveryAddress(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectOrderNode(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectOrderSkuMp(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectOrderLogisticMp(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectOrderStateLog(ctx, out); err != nil {
		return nil, err
	}
	return out, err
}

// injectStore 获取店铺信息
func (s *SellerOrderExportListLogic) injectStore(ctx context.Context, out []*model.SellerOrderExportVo) error {
	uIds := make([]uint, 0, len(out))
	storeIds := make([]uint, 0, len(out))
	for i := range out {
		uIds = append(uIds, out[i].BuyerId)
		storeIds = append(storeIds, out[i].BuyerStoreId)
	}

	userInfo, errUserInfo := service.UserInfo().Gets(ctx, uIds)
	if errUserInfo != nil {
		return errUserInfo
	}

	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}

	for _, vo := range out {
		for _, u := range userInfo {
			if u.UserId == vo.BuyerId {
				vo.BuyerInfo = u
			}
		}
		if _, ok := storeBaseMap[vo.BuyerStoreId]; ok {
			vo.BuyerStore = storeBaseMap[vo.BuyerStoreId]
		}
	}

	return nil
}

// injectDeliveryAddress 获取配送地址
func (s *SellerOrderExportListLogic) injectDeliveryAddress(ctx context.Context, out []*model.SellerOrderExportVo) error {
	orderIds := make([]string, 0, len(out))
	for i := range out {
		orderIds = append(orderIds, out[i].OrderId)
	}

	//配送地址
	orderDeliveryAddress, errOrderDeliveryAddress := dao.OrderDeliveryAddress.Gets(ctx, orderIds)
	if errOrderDeliveryAddress != nil {
		return errOrderDeliveryAddress
	}

	for _, vo := range out {
		for _, d := range orderDeliveryAddress {
			if d.OrderId == vo.OrderId {
				vo.Delivery = d
			}
		}
	}

	return nil
}

// injectOrderNode 获取留言备注
func (s *SellerOrderExportListLogic) injectOrderNode(ctx context.Context, out []*model.SellerOrderExportVo) error {
	orderIds := make([]string, 0, len(out))
	for i := range out {
		orderIds = append(orderIds, out[i].OrderId)
	}

	//配送地址
	orderNote, errOrderNote := dao.OrderNote.Find(ctx, &do.OrderNoteListInput{
		Where: do.OrderNote{
			ObjId: orderIds,
		},
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.OrderNote.Columns().CreatedAt,
		},
	})
	if errOrderNote != nil {
		return errOrderNote
	}

	for _, vo := range out {
		vo.Message = make([]*entity.OrderNote, 0)
		vo.Remark = make([]*entity.OrderNote, 0)
		for _, n := range orderNote {
			if n.ObjId == vo.OrderId {
				if model.NoteTypeEnum(n.NoteType) == consts.NoteTypeOrderMsg {
					vo.Message = append(vo.Message, n)
				} else {
					vo.Remark = append(vo.Remark, n)
				}
			}
		}
	}

	return nil
}

// injectOrderNode 获取留言备注
func (s *SellerOrderExportListLogic) injectOrderSkuMp(ctx context.Context, out []*model.SellerOrderExportVo) error {
	orderIds := make([]string, 0, len(out))
	for i := range out {
		orderIds = append(orderIds, out[i].OrderId)
	}

	type tmp struct {
		OrderId    string                 `json:"order_id"   `
		ItemId     uint64                 `json:"item_id"  `
		ItemEnable model.ProductStateEnum `json:"item_enable" `
	}
	var stat []*tmp
	err := dao.OrderItem.Ctx(ctx).As("oi").InnerJoin(dao.ProductItem.Table(), "pi", "oi.item_id = pi.item_id").
		WhereIn("oi."+dao.OrderItem.Columns().OrderId, orderIds).
		Fields("oi.order_id, oi.item_id, pi.item_enable").Scan(&stat)
	if err != nil {
		return err
	}
	mp := make(map[string]map[uint64]model.ProductStateEnum)
	for _, vo := range stat {
		if _, ok := mp[vo.OrderId]; !ok {
			mp[vo.OrderId] = make(map[uint64]model.ProductStateEnum)
		}
		mp[vo.OrderId][vo.ItemId] = vo.ItemEnable
	}
	for _, vo := range out {
		if _, ok := mp[vo.OrderId]; ok {
			vo.SkuMp = mp[vo.OrderId]
		}
	}

	return nil
}

// injectOrderNode 获取留言备注
func (s *SellerOrderExportListLogic) injectOrderLogisticMp(ctx context.Context, out []*model.SellerOrderExportVo) error {
	orderIds := make([]string, 0, len(out))
	for i := range out {
		orderIds = append(orderIds, out[i].OrderId)
	}

	type tmp struct {
		OrderId     string  `json:"order_id"`
		OrderItemId uint64  `json:"order_item_id"`
		Quantity    float64 `json:"quantity"`
	}
	var stat []*tmp
	err := dao.OrderLogisticsItem.Ctx(ctx).WhereIn(dao.OrderLogisticsItem.Columns().OrderId, orderIds).
		Where(dao.OrderLogisticsItem.Columns().LogisticState, consts.LogisticsStateShipped).
		Fields("order_id,order_item_id, sum(quantity) as quantity").
		Group(dao.OrderLogisticsItem.Columns().OrderId, dao.OrderLogisticsItem.Columns().OrderItemId).Scan(&stat)
	if err != nil {
		return err
	}
	mp := make(map[string]map[uint64]float64)
	for _, vo := range stat {
		if _, ok := mp[vo.OrderId]; !ok {
			mp[vo.OrderId] = make(map[uint64]float64)
		}
		mp[vo.OrderId][vo.OrderItemId] = vo.Quantity
	}
	for _, vo := range out {
		if _, ok := mp[vo.OrderId]; ok {
			vo.LogisticMp = mp[vo.OrderId]
		}
	}

	return nil
}

// injectOrderNode 获取留言备注
func (s *SellerOrderExportListLogic) injectOrderStateLog(ctx context.Context, out []*model.SellerOrderExportVo) error {
	orderIds := make([]string, 0, len(out))
	for i := range out {
		orderIds = append(orderIds, out[i].OrderId)
	}

	var stat []*entity.OrderStateLog
	err := dao.OrderStateLog.Ctx(ctx).WhereIn(dao.OrderStateLog.Columns().OrderId, orderIds).
		WhereIn(dao.OrderStateLog.Columns().OrderStatePreId, consts.ORDER_STATE_WAIT_FINANCE_REVIEW).Scan(&stat)
	if err != nil {
		return err
	}
	mp := make(map[string][]*entity.OrderStateLog)
	for _, vo := range stat {
		if _, ok := mp[vo.OrderId]; !ok {
			mp[vo.OrderId] = make([]*entity.OrderStateLog, 0)
		}
		mp[vo.OrderId] = append(mp[vo.OrderId], vo)
	}
	for _, vo := range out {
		if _, ok := mp[vo.OrderId]; ok {
			vo.Logs = mp[vo.OrderId]
		}
	}

	return nil
}

type OrderPickStat struct {
	WarehouseId int64                     `json:"warehouse_id"                     ` // 所属仓库
	OrderItemId uint64                    `json:"order_item_id"                    ` // 编号
	ItemId      uint64                    `json:"item_id"                          ` // 货品编号
	ItemName    string                    `json:"item_name"                        ` // 商品名称
	UnitId      int64                     `json:"unit_id"                          ` // 单位编码
	ItemUnit    string                    `json:"item_unit"                        ` // 商品单位
	ItemUnitVo  []*entity.ProductItemUnit `json:"-"                                ` // 商品单位
	Quantity    float64                   `json:"quantity"                         `
}
type OrderPickExportVo struct {
	WarehouseId   int64                `json:"warehouse_id"                     ` // 所属仓库
	ItemId        uint64               `json:"item_id"                          ` // 货品编号
	ItemName      string               `json:"item_name"                        ` // 商品名称
	UnitId        int64                `json:"unit_id"                          ` // 单位编码
	UnitName      string               `json:"unit_name"                        ` // 商品单位
	Quantity      float64              `json:"quantity"                         `
	SkuSpec       []*model.ISpecVo     `json:"sku_spec"                         ` // 商品规格
	WarehouseBase entity.WarehouseBase `json:"warehouse_base"`
}

// List 分页读取
func (s *SellerOrderPickExportListLogic) list(ctx context.Context, p *model.SellerOrderListInput) (out []*OrderPickStat, err error) {
	in := s.BuildQuery(ctx, p)
	query := s.BuildModel(ctx, p, in)

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}
	// 分页
	query = s.BuildFields(ctx, in, query).Page(1, 10000)

	s1 := dao.StockBillItem.DB().Model("? as a", query).
		InnerJoin(dao.StockBillItem.Table(), "b", "a.order_id = b.order_id").
		InnerJoin(dao.OrderItemInfo.Table(), "c", "b.order_item_id = c.order_item_id").
		Where("b."+dao.StockBillItem.Columns().TransportTypeId, consts.StockOutSale).
		Group("b.warehouse_id", "b.order_item_id").
		OrderDesc("item_name").OrderDesc("warehouse_id").
		Fields("b.warehouse_id", "b.order_item_id",
			"SUM ( b.bill_item_quantity ) as quantity",
			"(array_agg(b.item_id))[1] as item_id",
			"(array_agg(b.item_name))[1] as item_name",
			"(array_agg(b.unit_id))[1] as unit_id",
			"(array_agg(c.item_unit))[1] as item_unit",
		)
	out = make([]*OrderPickStat, 0)
	// 对象转换
	if err := s1.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// Do H5订单列表
func (s *SellerOrderPickExportListLogic) Do(ctx context.Context, in *model.SellerOrderListInput) (out []*OrderPickExportVo, err error) {
	setup, errSetup := service.StoreSetup().Get(ctx, service.BizCtx().GetStoreId(ctx))
	if errSetup != nil {
		return nil, errSetup
	}
	s.setup = setup

	stat, errList := s.list(ctx, in)
	if errList != nil {
		return nil, errList
	}

	out = make([]*OrderPickExportVo, 0)
	if len(stat) == 0 {
		return out, nil
	}
	mp := make(map[string]*OrderPickExportVo)
	for _, vo := range stat {
		if err := gconv.Scan(vo.ItemUnit, &vo.ItemUnitVo); err != nil {
			return nil, err
		}
		unitRate := s.getUnitRate(ctx, vo.ItemUnitVo, vo.UnitId)
		base := s.getBaseRate(ctx, vo.ItemUnitVo)
		quantity, _ := decimal.NewFromFloat(vo.Quantity).Mul(decimal.NewFromFloat(unitRate)).Float64()
		key := fmt.Sprintf("%d_%d", vo.WarehouseId, vo.ItemId)
		if _, ok := mp[key]; !ok {
			mp[key] = &OrderPickExportVo{
				WarehouseId:   vo.WarehouseId,
				ItemId:        vo.ItemId,
				ItemName:      vo.ItemName,
				UnitId:        base.UnitId,
				UnitName:      base.UnitName,
				Quantity:      quantity,
				SkuSpec:       make([]*model.ISpecVo, 0),
				WarehouseBase: entity.WarehouseBase{},
			}
		} else {
			mp[key].Quantity, _ = decimal.NewFromFloat(mp[key].Quantity).Add(decimal.NewFromFloat(quantity)).Float64()
		}
	}

	for _, vo := range mp {
		out = append(out, vo)
	}

	if err := s.injectSkuSpec(ctx, out); err != nil {
		return nil, err
	}

	if err := s.injectWarehouseBase(ctx, out); err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].ItemName == out[j].ItemName {
			return out[i].WarehouseBase.Name < out[j].WarehouseBase.Name
		}
		return out[i].ItemName < out[j].ItemName
	})
	return out, err
}

// injectStore 获取店铺信息
func (s *SellerOrderPickExportListLogic) injectSkuSpec(ctx context.Context, out []*OrderPickExportVo) error {
	itemIds := make([]uint64, 0, len(out))
	for i := range out {
		itemIds = append(itemIds, out[i].ItemId)
	}

	mp, err := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if err != nil {
		return err
	}

	for _, vo := range out {
		if _, ok := mp[vo.ItemId]; ok {
			vo.SkuSpec = mp[vo.ItemId]
		}
	}

	return nil
}

// injectStore 获取店铺信息
func (s *SellerOrderPickExportListLogic) injectWarehouseBase(ctx context.Context, out []*OrderPickExportVo) error {
	ids := make([]int64, 0, len(out))
	for i := range out {
		ids = append(ids, out[i].WarehouseId)
	}

	mp, err := dao.WarehouseBase.Find(ctx, nil, do.WarehouseBase{Id: ids})
	if err != nil {
		return err
	}

	for _, vo := range out {
		for _, item := range mp {
			if item.Id == vo.WarehouseId {
				vo.WarehouseBase = *item
			}
		}
	}

	return nil
}

func (s *SellerOrderPickExportListLogic) getUnitRate(ctx context.Context, in []*entity.ProductItemUnit, unitId int64) float64 {
	for _, unit := range in {
		if unit.UnitId == unitId {
			return unit.UnitRate
		}
	}
	return 1
}

func (s *SellerOrderPickExportListLogic) getBaseRate(ctx context.Context, in []*entity.ProductItemUnit) *entity.ProductItemUnit {
	for _, unit := range in {
		if unit.IsBase {
			return unit
		}
	}
	return nil
}
