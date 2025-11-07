package analytics

import (
	"context"
	"math"
	"sort"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/mtime"
	"yinglianai.com/utility/pgsql_func"
)

type sAnalyticsForBuyer struct{}

type (

	// StatCategoryAvgPrice 统计分类平均价格
	StatCategoryAvgPrice struct {
		AvgPrice   float64 `json:"avg_price"`   // 平均价格
		CategoryId int     `json:"category_Id"` // 分类id
		Key        string  `json:"x"     `      // 时间
	}

	// StatCategoryQuantity 统计分类数量
	StatCategoryQuantity struct {
		AvgPrice   float64 `json:"avg_price"`   // 平均价格
		Quantity   float64 `json:"quantity"`    // 数量
		CategoryId int     `json:"category_Id"` // 分类id
		Key        string  `json:"x"     `      // 时间
	}
)

func init() {
	service.RegisterAnalyticsForBuyer(NewAnalyticsForBuyer())
}

func NewAnalyticsForBuyer() *sAnalyticsForBuyer {
	return &sAnalyticsForBuyer{}
}

// StatOrderAmount 获取销售金额
func (s sAnalyticsForBuyer) StatOrderAmount(ctx context.Context, in *model.BuyerAnalyticsInput) (float64, error) {
	mOrderBase := dao.OrderBase.Ctx(ctx).
		WhereNotIn(dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL, consts.ORDER_STATE_WAIT_PAY})

	if in.StartTime != nil {
		mOrderBase = mOrderBase.WhereGTE(dao.OrderBase.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		mOrderBase = mOrderBase.WhereLT(dao.OrderBase.Columns().CreatedAt, in.EndTime)
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		mOrderBase = mOrderBase.Where(dao.OrderBase.Columns().BuyerStoreId, in.BuyerStoreId)
	}

	orderPaymentAmount, errPaymentAmount := mOrderBase.Sum(dao.OrderBase.Columns().OrderPaymentAmount)

	if errPaymentAmount != nil {
		return 0, errPaymentAmount
	}

	mOrderBase = mOrderBase.Fields(dao.OrderBase.Columns().OrderId)

	// 扣除掉退款的钱，才是最终的采购额
	mOrderReturn := dao.OrderData.Ctx(ctx).
		WhereIn(dao.OrderData.Columns().OrderId, mOrderBase)

	orderReturnAmount, errReturn := mOrderReturn.Sum(dao.OrderData.Columns().OrderRefundAgreeAmount)

	if errReturn != nil {
		return 0, errReturn
	}

	res := orderPaymentAmount - orderReturnAmount

	return res, nil
}

// GetOrderAmountGraph 获取销售金额时间线
func (s sAnalyticsForBuyer) GetOrderAmountGraph(ctx context.Context, in *model.BuyerAnalyticsInput) (*model.OrderAmountTimeline, error) {
	res := &model.OrderAmountTimeline{
		Amount:    make([]*model.Timeline, 0),
		AvgAmount: make([]*model.Timeline, 0),
	}
	amount, err := s.dealOrderAmountGraph(ctx, in)
	if err != nil {
		return nil, err
	}
	res.Amount = amount
	//avgAmount, err := s.dealOrderAvgAmountGraph(ctx, in)
	//if err != nil {
	//	return nil, err
	//}
	//res.AvgAmount = avgAmount

	return res, nil
}

// findOrderAmountGraph 获取销售金额时间线
func (s sAnalyticsForBuyer) dealOrderAmountGraph(ctx context.Context, in *model.BuyerAnalyticsInput) ([]*model.Timeline, error) {
	res, err := s.findOrderAmountGraph(ctx, in)
	if err != nil {
		return res, err
	}

	res = mtime.FullTimeSequence(res, in.StartTime.Time, in.EndTime.Time, "Key")
	return res, nil
}

// findOrderAmountGraph 获取销售金额时间线
func (s sAnalyticsForBuyer) dealOrderAvgAmountGraph(ctx context.Context, in *model.BuyerAnalyticsInput) ([]*model.Timeline, error) {
	res, err := s.findOrderAvgAmountGraph(ctx, in)
	if err != nil {
		return res, err
	}
	res = mtime.FullTimeSequence(res, in.StartTime.Time, in.EndTime.Time, "Key")
	return res, nil
}

// findOrderAmountGraph 获取销售金额时间线
func (s sAnalyticsForBuyer) findOrderAmountGraph(ctx context.Context, in *model.BuyerAnalyticsInput) ([]*model.Timeline, error) {
	m := dao.OrderItem.Ctx(ctx).As("oi").InnerJoin(dao.OrderBase.Table(), "ob", "oi.order_id = ob.order_id").
		Fields("sum( oi.order_item_amount - oi.order_item_return_agree_amount) y",
			pgsql_func.DateTrunc("oi.created_at", "x", in.StartTime.Time, in.EndTime.Time),
		).
		Group("x").
		Order("x asc")

	m = m.WhereNotIn("ob."+dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL, consts.ORDER_STATE_WAIT_PAY})
	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderItem.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderItem.Columns().CreatedAt, in.EndTime)
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		m = m.Where("oi."+dao.OrderItem.Columns().BuyerStoreId, in.BuyerStoreId)
	}

	res := make([]*model.Timeline, 0)
	if err := m.Scan(&res); err != nil {
		return res, err
	}

	return res, nil
}

// select sum(a.quantit*b.avg_price) as amount,a.aa
// from (
//
//	SELECT
//	  sum( order_item_quantity ) AS quantit,
//	  category_id,
//	  date_trunc('hour', created_at) as aa
//	FROM
//	  trade_order_item
//	GROUP BY
//	  category_id,aa
//
// ) as a
// INNER JOIN (
//
//	SELECT
//	  SUM ( order_item_amount ) / sum ( order_item_quantity ) AS avg_price,
//	  category_id,
//	  date_trunc('hour', created_at) as aa
//	FROM
//	  trade_order_item
//	GROUP BY
//	  category_id,aa
//
// ) as b on a.category_id =b.category_id and a.aa=b.aa  GROUP BY a.aa
//
// findOrderAmountGraph 获取销售金额时间线
func (s sAnalyticsForBuyer) findOrderAvgAmountGraph(ctx context.Context, in *model.BuyerAnalyticsInput) ([]*model.Timeline, error) {
	m := dao.OrderItem.Ctx(ctx).As("oi").InnerJoin(dao.OrderBase.Table(), "ob", "oi.order_id = ob.order_id").
		Fields("oi." + dao.OrderItem.Columns().CategoryId).
		Group("oi." + dao.OrderItem.Columns().CategoryId)

	m = m.WhereNotIn("ob."+dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL, consts.ORDER_STATE_WAIT_PAY})
	if in.StartTime != nil {
		m = m.WhereGTE("oi."+dao.OrderItem.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		m = m.WhereLT("oi."+dao.OrderItem.Columns().CreatedAt, in.EndTime)
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		m = m.Where("oi."+dao.OrderItem.Columns().BuyerStoreId, in.BuyerStoreId)
	}
	// 统计分类平均价格
	s1 := dao.OrderItem.Ctx(ctx).
		Fields(
			"round(sum(order_item_amount)/sum(order_item_quantity),2) avg_price",
			pgsql_func.DateTrunc("created_at", "x", in.StartTime.Time, in.EndTime.Time),
			"category_id",
		).
		Group("category_id,x")

	s1 = s1.WhereIn(dao.OrderItem.Columns().CategoryId, m)
	if in.StartTime != nil {
		s1 = s1.WhereGTE(dao.OrderItem.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		s1 = s1.WhereLT(dao.OrderItem.Columns().CreatedAt, in.EndTime)
	}

	avgPriceList := make([]*StatCategoryAvgPrice, 0)
	if err := s1.Scan(&avgPriceList); err != nil {
		return nil, err
	}

	// 统计分类购买数量
	s2 := dao.OrderItem.Ctx(ctx).
		Fields(
			"sum(order_item_quantity) quantity",
			pgsql_func.DateTrunc("created_at", "x", in.StartTime.Time, in.EndTime.Time),
			"category_id",
		).
		Group("category_id,x")

	if in.StartTime != nil {
		s2 = s2.WhereGTE(dao.OrderItem.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		s2 = s2.WhereLT(dao.OrderItem.Columns().CreatedAt, in.EndTime)
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		s2 = s2.Where(dao.OrderItem.Columns().BuyerStoreId, in.BuyerStoreId)
	}
	avgQuantityList := make([]*StatCategoryQuantity, 0)
	if err := s2.Scan(&avgQuantityList); err != nil {
		return nil, err
	}

	// 在内存中计算, 市场评价采购额：分类平均价格 * 分类购买数量
	for i := range avgQuantityList {
		for j := range avgPriceList {
			if avgQuantityList[i].CategoryId == avgPriceList[j].CategoryId &&
				avgQuantityList[i].Key == avgPriceList[j].Key {

				avgQuantityList[i].AvgPrice = avgPriceList[j].AvgPrice
			}
		}
	}
	resMp := make(map[string]*model.Timeline, len(avgQuantityList))
	for i := range avgQuantityList {
		if _, ok := resMp[avgQuantityList[i].Key]; !ok {
			resMp[avgQuantityList[i].Key] = &model.Timeline{
				Key: avgQuantityList[i].Key,
				Val: avgQuantityList[i].Quantity * avgQuantityList[i].AvgPrice,
			}
		} else {
			resMp[avgQuantityList[i].Key].Val += avgQuantityList[i].Quantity * avgQuantityList[i].AvgPrice
		}
	}
	res := make([]*model.Timeline, 0, len(resMp))
	for _, v := range resMp {
		v.Val = math.Round(v.Val*100) / 100
		res = append(res, v)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].Key < res[j].Key
	})

	return res, nil
}

// GetPtPriceCmpList 商品价格对比
func (s sAnalyticsForBuyer) GetPtPriceCmpList(ctx context.Context, in *model.BuyerPtPriceCmpInput) (*model.BuyerPtPriceCmpOutput, error) {
	switch in.Sidx {
	case "range":
		in.Sidx = "price_rate"
	case "amount":
		in.Sidx = "order_item_amount"
	case "price":
		in.Sidx = "order_item_sale_price"
	}
	res, err := s.findPtPriceCmpList(ctx, in)
	if err != nil {
		return nil, err
	}

	if err := s.renderPtPriceCmpList(ctx, res); err != nil {
		return nil, err
	}
	return res, nil
}

//采购额列表SQL：
//SELECT
//  item_id,order_item_id,order_item_amount,avg_price,order_item_sale_price,(order_item_sale_price-avg_price)/avg_price *100 as price_rate
//from (
//    SELECT
//      item_id,
//      (array_agg(order_item_id))[1] AS order_item_id,
//      sum(order_item_amount) as order_item_amount,
//      (array_agg(avg_price))[1] AS avg_price,
//      (array_agg(order_item_sale_price))[1] AS order_item_sale_price
//    FROM(
//        SELECT
//          a.avg_price,
//          b.order_item_id,
//          b.order_item_sale_price,
//          b.order_item_amount,
//          b.item_id
//        FROM  (
//            SELECT
//              SUM( order_item_amount ) / sum(order_item_quantity) AS avg_price,
//              category_id
//            FROM
//              trade_order_item
//            GROUP BY
//              category_id
//        )  AS a
//        INNER JOIN trade_order_item AS b ON a.category_id = b.category_id
//        ORDER BY b.item_id desc,b.created_at desc
//    ) as C GROUP BY item_id
//) as D
//ORDER BY rate asc

// findPtPriceCmpList 采购额列表,按幅度排序
func (s sAnalyticsForBuyer) findPtPriceCmpList(ctx context.Context, in *model.BuyerPtPriceCmpInput) (*model.BuyerPtPriceCmpOutput, error) {
	s1 := dao.OrderItem.Ctx(ctx).
		Fields("SUM(order_item_amount)/sum(order_item_quantity) avg_price,category_id").
		Group(dao.OrderItem.Columns().CategoryId)

	if in.StartTime != nil {
		s1 = s1.WhereGTE(dao.OrderItem.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		s1 = s1.WhereLT(dao.OrderItem.Columns().CreatedAt, in.EndTime)
	}

	s2 := dao.OrderItem.DB().Model("? as a", s1).
		InnerJoin(dao.OrderItem.Table(), "b", "a.category_id = b.category_id").
		InnerJoin(dao.OrderBase.Table(), "d", "b.order_id =d.order_id").
		Fields(
			"a.avg_price",
			"b.order_item_id",
			"b.order_item_sale_price",
			"b.order_item_amount",
			"b.item_id",
		).
		Order("b.item_id desc,b.created_at desc")

	s2 = s2.WhereNotIn("d."+dao.OrderBase.Columns().OrderStateId, []uint{consts.ORDER_STATE_CANCEL, consts.ORDER_STATE_WAIT_PAY})
	if in.StartTime != nil {
		s2 = s2.WhereGTE("b."+dao.OrderItem.Columns().CreatedAt, in.StartTime)
	}
	if in.EndTime != nil {
		s2 = s2.WhereLT("b."+dao.OrderItem.Columns().CreatedAt, in.EndTime)
	}
	if !g.IsEmpty(in.BuyerStoreId) {
		s2 = s2.Where("b."+dao.OrderItem.Columns().BuyerStoreId, in.BuyerStoreId)
	}

	s3 := dao.OrderItem.DB().Model("? as c", s2).
		Group("item_id").
		Fields(
			"item_id",
			"(array_agg(order_item_id))[1] order_item_id",
			"sum(order_item_amount) order_item_amount",
			"(array_agg(avg_price))[1] avg_price",
			"(array_agg(order_item_sale_price))[1] order_item_sale_price",
		)

	s4 := dao.OrderItem.DB().Model("? as d", s3)

	out := &model.BuyerPtPriceCmpOutput{
		Items: make([]*model.BuyerPtPriceCmpVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size
	// 查询记录总数
	count, err1 := s4.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))
	s4 = s4.Fields(
		"item_id",
		"order_item_id",
		"order_item_amount",
		"avg_price",
		"order_item_sale_price",
		"round((order_item_sale_price-avg_price)/avg_price *100,2) price_rate",
	).Order(in.Sidx+" "+in.Sort).Page(in.Page, in.Size)
	// 对象转换
	if err := s4.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// renderPtPriceCmpList 渲染返回字段
func (s sAnalyticsForBuyer) renderPtPriceCmpList(ctx context.Context, in *model.BuyerPtPriceCmpOutput) error {
	if len(in.Items) == 0 {
		return nil
	}
	ids := make([]uint64, 0)
	for _, item := range in.Items {
		ids = append(ids, item.OrderItemId)
	}
	res, err := service.OrderItem().Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{
		OrderItemId: ids,
	}})
	if err != nil {
		return err
	}
	for i := range in.Items {
		for k := range res {
			if in.Items[i].OrderItemId == res[k].OrderItemId {
				in.Items[i].ItemName = res[k].ItemName
				in.Items[i].OrderItemImage = res[k].OrderItemImage
			}
		}
	}

	return nil
}
