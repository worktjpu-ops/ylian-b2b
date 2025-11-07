package trade

import (
	"context"
	"fmt"
	"reflect"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/fyexcel"
)

type sSellerOrder struct{}

func init() {
	service.RegisterSellerOrder(NewSellerOrder())
}

func NewSellerOrder() *sSellerOrder {
	return &sSellerOrder{}
}

// GetDetail 供应商订单详情
func (s *sSellerOrder) GetDetail(ctx context.Context, in *model.SellerOrderDetailInput) (*model.SellerOrderDetailVo, error) {
	return NewSellerOrderDetailLogic().GetDetail(ctx, in)
}

// GetDetailSku 供应商订单详情
func (s *sSellerOrder) GetDetailSku(ctx context.Context, in *model.SellerOrderDetailSkuInput) ([]*model.SellerOrderDetailItemVo, error) {
	return NewSellerOrderDetailLogic().GetDetailSku(ctx, in)
}

// GetList 供应商订单列表
func (s *sSellerOrder) GetList(ctx context.Context, in *model.SellerOrderListInput) (out *model.SellerOrderListOutput, err error) {
	return NewSellerOrderListLogic().Do(ctx, in)
}

// ExportList 订单列表导出
func (s *sSellerOrder) ExportList(ctx context.Context, in *model.SellerOrderListInput) error {
	sheetName := "Sheet1"
	customerListTable := fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{Header: "订单号", ColWidth: 25},
			//{Header: "订单类型", ColWidth: 20},
			{Header: "订单状态", ColWidth: 20},
			{Header: "订单创建时间", ColWidth: 25},
			{Header: "付款方式", ColWidth: 20},
			{Header: "商品合计金额", ColWidth: 25, Style: &excelize.Style{NumFmt: 2}, Kind: reflect.Float64},
			{Header: "全部商品名称", ColWidth: 30},
			{Header: "收货人", ColWidth: 20},
			{Header: "收货人联系电话", ColWidth: 25},
			{Header: "收货地址", ColWidth: 30},
			{Header: "买家留言", ColWidth: 30},
			{Header: "客户名称", ColWidth: 20},
			{Header: "商家订单备注", ColWidth: 30},
			{Header: "收货信息", ColWidth: 20},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
	export := fyexcel.NewTableExport(customerListTable)
	list, errList := NewSellerOrderExportListLogic().Do(ctx, in)
	if errList != nil {
		return errList
	}

	if len(list) > 0 {
		rows := make([][]interface{}, 0, len(list))
		for _, v := range list {
			rows = append(rows, []interface{}{
				v.OrderId,
				//s.getOrderSrc(ctx, v),
				s.getOrderStateMsg(ctx, v),
				gvar.New(v.CreatedAt).String(),
				s.getPaymentTypeIdMsg(ctx, v),
				decimal.NewFromFloat(v.OrderBase.OrderPaymentAmount).Round(2).InexactFloat64(),
				gvar.New(v.OrderTitle).String(),
				gvar.New(v.Delivery.DaName).String(),
				gvar.New(v.Delivery.DaMobile).String(),
				s.formatDelivery(ctx, v.Delivery),
				gstr.JoinAny(array.Column(v.Message, "Note"), ";"),
				gvar.New(v.BuyerStore.StoreName).String(),
				gstr.JoinAny(array.Column(v.Remark, "Note"), ";"),
				s.getReceivedMsg(ctx, v),
			})
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "product_list.xlsx"); err != nil {
		return err
	}
	return nil
}

// ExportSkuList 订单商品详情导出
func (s *sSellerOrder) ExportSkuList(ctx context.Context, in *model.SellerOrderListInput) error {
	sheetName := "Sheet1"
	dp := 2
	customerListTable := fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{Header: "订单号", ColWidth: 25},
			{Header: "商品名称", ColWidth: 25},
			//{Header: "订单类型", ColWidth: 15},
			{Header: "订单状态", ColWidth: 20},
			{Header: "发货状态", ColWidth: 25},
			{Header: "订单创建时间", ColWidth: 25},
			{Header: "付款方式", ColWidth: 20},
			//{Header: "商品合计金额", ColWidth: 25},
			{Header: "收货人", ColWidth: 20},
			{Header: "收货人联系电话", ColWidth: 25},
			{Header: "收货地址", ColWidth: 30},
			{Header: "买家留言", ColWidth: 30},
			{Header: "客户名称", ColWidth: 20},
			{Header: "商家订单备注", ColWidth: 30},
			{Header: "收货信息", ColWidth: 20},
			{Header: "操作备注", ColWidth: 25},
			//{Header: "商品名称", ColWidth: 25},
			//{Header: "商品状态", ColWidth: 25},
			{Header: "商品规格", ColWidth: 25},
			{Header: "商品售价", ColWidth: 20, Style: &excelize.Style{NumFmt: 2, DecimalPlaces: &dp}, Kind: reflect.Float64},
			{Header: "商品单位", ColWidth: 20},
			{Header: "商品数量", ColWidth: 20, Style: &excelize.Style{NumFmt: 2, DecimalPlaces: &dp}, Kind: reflect.Float64},
			{Header: "商品金额小计", ColWidth: 20, Style: &excelize.Style{NumFmt: 2, DecimalPlaces: &dp}, Kind: reflect.Float64},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
	export := fyexcel.NewTableExport(customerListTable)
	list, errList := NewSellerOrderExportListLogic().Do(ctx, in)
	if errList != nil {
		return errList
	}

	if len(list) > 0 {
		rows := make([][]interface{}, 0, len(list))
		for _, v := range list {
			stateLog := make([]string, 0)
			for _, log := range v.Logs {
				if _, ok := consts.OrderStateMap[log.OrderStateId]; !ok {
					continue
				}
				stateLog = append(stateLog, fmt.Sprintf("%s：%s", consts.OrderStateMap[log.OrderStatePreId], log.OrderStateNote))
			}
			for _, sku := range v.Items {
				rows = append(rows, []interface{}{
					v.OrderId,
					gvar.New(sku.ItemName).String(),
					//s.getOrderSrc(ctx, v),
					s.getOrderStateMsg(ctx, v),
					s.getShippedStateMsg(ctx, v, sku), // 发货状态
					gvar.New(v.CreatedAt).String(),
					s.getPaymentTypeIdMsg(ctx, v),
					//decimal.NewFromFloat(v.OrderBase.OrderPaymentAmount).StringFixed(2),
					gvar.New(v.Delivery.DaName).String(),
					gvar.New(v.Delivery.DaMobile).String(),
					s.formatDelivery(ctx, v.Delivery),
					gstr.JoinAny(array.Column(v.Message, "Note"), ";"),
					gvar.New(v.BuyerStore.StoreName).String(),
					gstr.JoinAny(array.Column(v.Remark, "Note"), ";"),
					s.getReceivedMsg(ctx, v),
					gstr.Join(stateLog, "；"), // 操作备注
					//gvar.New(sku.ItemName).String(),
					//s.getPtStateMsg(ctx, v, sku.ItemId),
					s.formatSpec(ctx, sku.ItemInfo.SkuSpec),
					decimal.NewFromFloat(sku.OrderItemSalePrice).Round(2).InexactFloat64(),
					gvar.New(sku.ItemInfo.UnitName).String(),
					decimal.NewFromFloat(sku.OrderItemQuantity).Round(2).InexactFloat64(),
					decimal.NewFromFloat(sku.OrderItemAmount).Round(2).InexactFloat64(),
				})
			}
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "product_list.xlsx"); err != nil {
		return err
	}
	return nil
}
func (s *sSellerOrder) formatSpec(ctx context.Context, in []*model.ISpecVo) string {
	res := make([]string, 0)
	for _, v := range in {
		res = append(res, fmt.Sprintf("%s:%s", v.Name, v.Item.Name))
	}
	return gstr.Join(res, ",")
}

func (s *sSellerOrder) formatDelivery(ctx context.Context, in *entity.OrderDeliveryAddress) string {
	return gstr.Join([]string{in.DaProvince, in.DaCounty, in.DaCounty, in.DaAddress}, "")
}
func (s *sSellerOrder) getReceivedMsg(ctx context.Context, in *model.SellerOrderExportVo) string {
	orderReceivedMsg := map[uint]string{
		consts.ORDER_RECEIVE_STATE_NO:   "未收货",
		consts.ORDER_RECEIVE_STATE_PART: "部分收货",
		consts.ORDER_RECEIVE_STATE_YES:  "已收货",
	}
	if _, ok := orderReceivedMsg[in.OrderIsReceived]; !ok {
		return ""
	}
	return orderReceivedMsg[in.OrderIsReceived]
}
func (s *sSellerOrder) getOrderSrc(ctx context.Context, in *model.SellerOrderExportVo) string {
	if in.SrcOrderId == "seller" {
		return "商家下单"
	}
	return "客户下单"
}
func (s *sSellerOrder) getOrderStateMsg(ctx context.Context, in *model.SellerOrderExportVo) string {
	if in.OrderStateId == consts.ORDER_STATE_PICKING && in.OrderIsOut == consts.ORDER_PICKING_STATE_PART {
		return "部分出库"
	}
	if in.OrderStateId == consts.ORDER_STATE_WAIT_SHIPPING && in.OrderIsShipped == consts.ORDER_SHIPPED_STATE_PART {
		return "部分发货"
	}
	if _, ok := consts.OrderStateMap[in.OrderStateId]; !ok {
		return ""
	}
	return consts.OrderStateMap[in.OrderStateId]
}
func (s *sSellerOrder) getPaymentTypeIdMsg(ctx context.Context, in *model.SellerOrderExportVo) string {
	if _, ok := consts.PaymentTypeIdMap[in.PaymentTypeId]; !ok {
		return ""
	}
	return consts.PaymentTypeIdMap[in.PaymentTypeId]
}
func (s *sSellerOrder) getPtStateMsg(ctx context.Context, in *model.SellerOrderExportVo, itemId uint64) string {
	if _, ok := in.SkuMp[itemId]; !ok {
		return ""
	}

	if in.SkuMp[itemId] == consts.ProductStateNormal {
		return "已上架"
	}
	if in.SkuMp[itemId] == consts.ProductStateOffTheShelf {
		return "已下架"
	}
	return ""
}
func (s *sSellerOrder) getShippedStateMsg(ctx context.Context, in *model.SellerOrderExportVo, item *model.SellerOrderItemVo) string {
	if in.OrderIsShipped == consts.ORDER_SHIPPED_STATE_NO {
		return "未发货"
	}
	if in.OrderIsShipped == consts.ORDER_SHIPPED_STATE_PART {
		if v, ok := in.LogisticMp[item.OrderItemId]; !ok {
			return "未发货"
		} else {
			if v == item.OrderItemQuantity {
				return "已发货"
			} else {
				return "部分发货"
			}
		}
	}
	if in.OrderIsShipped == consts.ORDER_SHIPPED_STATE_YES {
		return "已发货"
	}

	return ""
}

// ExportSkuPickList 订单商品出库导出
func (s *sSellerOrder) ExportSkuPickList(ctx context.Context, in *model.SellerOrderListInput) error {
	sheetName := "Sheet1"
	dp := 2
	customerListTable := fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{Header: "商品名称", ColWidth: 25},
			{Header: "商品规格", ColWidth: 25},
			{Header: "库存单位", ColWidth: 25},
			{Header: "仓库名称", ColWidth: 25},
			{Header: "出库数量", ColWidth: 30, Style: &excelize.Style{NumFmt: 2, DecimalPlaces: &dp}, Kind: reflect.Float64},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
	export := fyexcel.NewTableExport(customerListTable)

	list, errList := NewSellerOrderPickExportListLogic().Do(ctx, in)
	if errList != nil {
		return errList
	}

	if len(list) > 0 {
		rows := make([][]interface{}, 0, len(list))
		for _, v := range list {

			rows = append(rows, []interface{}{
				v.ItemName,
				s.formatSpec(ctx, v.SkuSpec),
				v.UnitName,
				v.WarehouseBase.Name,
				decimal.NewFromFloat(v.Quantity).Round(2).InexactFloat64(),
			})
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "product_list.xlsx"); err != nil {
		return err
	}
	return nil
}

// GetConsumeTrade 订单商品出库导出
func (s *sSellerOrder) GetConsumeTrade(ctx context.Context, orderId string) (*model.OrderConsumeTradeOutput, error) {
	info, errInfo := service.OrderInfo().Get(ctx, orderId)
	if errInfo != nil {
		return nil, errInfo
	}
	if info == nil {
		return nil, gerror.NewCode(code.OrderNoExists)
	}
	out := &model.OrderConsumeTradeOutput{
		List:      make([]*model.OrderConsumeRecordVo, 0),
		OrderInfo: info,
	}
	if errScan := gconv.Scan(out.OrderInfo.StateProcess, &out.StateProcessVo); errScan != nil {
		return nil, errScan
	}

	list, err := service.ConsumeTrade().Find(ctx, &model.ConsumeTradeListInput{
		Where: do.ConsumeTrade{
			OrderId: orderId, StoreId: service.BizCtx().GetStoreId(ctx),
		},
	})
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	out.ConsumeTrade = *list[0]
	mp, errStore := service.StoreBase().GetStoreBaseVoMap(ctx, []uint{out.BuyerStoreId})
	if errStore != nil {
		return nil, errStore
	}
	out.BuyerStore = mp[out.BuyerStoreId]

	listConsumeRecord, errConsumeRecord := service.ConsumeRecord().Find(ctx, &do.ConsumeRecordListInput{
		Where: do.ConsumeRecord{
			TradeTypeId: consts.TRADE_TYPE_SHOPPING,
			OrderId:     orderId,
			StoreId:     info.BuyerStoreId,
		},
	})
	if errConsumeRecord != nil {
		return nil, errConsumeRecord
	}
	settledAmount := decimal.NewFromFloat(0)
	for _, v := range listConsumeRecord {
		out.List = append(out.List, &model.OrderConsumeRecordVo{
			ConsumeRecord: *v,
		})
		settledAmount = settledAmount.Add(decimal.NewFromFloat(v.RecordTotal))
	}
	out.SettledAmount = settledAmount.Round(2).InexactFloat64()

	if out.OrderInfo.OrderIsPaid == consts.ORDER_PAID_STATE_YES {
		out.PendingReceiptAmount = 0
	} else {
		out.PendingReceiptAmount = decimal.NewFromFloat(out.OrderPaymentAmount).
			Sub(settledAmount).
			Sub(decimal.NewFromFloat(out.TradeDiscount)).
			Round(2).InexactFloat64()
	}

	return out, nil
}
