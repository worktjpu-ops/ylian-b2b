package trade

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/utility/code"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type OrderCreateLogic struct{}

func NewOrderCreateLogic() *OrderCreateLogic {
	return &OrderCreateLogic{}
}

// Checkout
/**
 * 生成订单数据，结算checkout预览及生成订单, 理论上属于订单模块
 * <p>
 * 1、购物车中商品基本信息读取
 * 2、格式化数据（阶梯价计算等等），店铺数据分组，商品仓库分组
 * 3、活动数据、优惠折扣团购等等
 * 4、活动商品数据满赠满减、加价购、换购等等
 * 5、根据选择，计算订单信息，将上一步权限验证并将结果计入数据中, 店铺商品总价 = 加价购商品总价 + 购物车非活动商品总价（按照限时折扣和团购价计算）
 * 6、
 * 7、结算使用部分
 * 7.1、可用店铺优惠券、店铺礼品卡、店铺红包
 * 7.2、可用平台红包、平台优惠券、礼品卡
 * 7.3、最终折扣计算(最终支付价格打折)
 * 7.4、计算每样商品的佣金
 * 7.5、计算最终运费，运费根据重量计费，同一店铺一次发货，商品独立计算快递费用不合理。
 * 9、计算总价
 *
 * formatCartRows 生成订单数据，结算checkout预览及生成订单
 * 1、购物车中商品基本信息读取
 * 2、店铺数据分组，商品仓库分组
 * 3、活动数据、优惠折扣、团购、（阶梯价计算）等等
 * 4、活动商品数据满赠、兑换等等
 * 5、根据选择，计算订单信息，将上一步权限验证并将结果计入数据中, 店铺商品总价 = 加价购商品总价 + 购物车非活动商品总价（按照限时折扣和团购价计算）
 * 6、
 *
 * @param in 购物车数据
 */

// getOrderDetail 获取订单详情
func (t *OrderCreateLogic) getOrderDetail(ctx context.Context, in *model.BuyerOrderAddInput) (out *model.OrderAddDetail, err error) {
	out = &model.OrderAddDetail{
		Items: make(map[uint]map[int]*model.StoreItemForOrderVo),
	}
	if err := t.injectOrderExtra(ctx, out, in); err != nil {
		return nil, err
	}

	// 店铺分组
	storeItemsMap, errStoreItemsMap := t.getStoreItemsMap(ctx, in)
	if errStoreItemsMap != nil {
		return nil, errStoreItemsMap
	}

	kinds := []uint{consts.PRODUCT_KIND_FUWU, consts.PRODUCT_KIND_CARD, consts.PRODUCT_KIND_EDU}
	// 店铺信息
	for storeId, whMp := range storeItemsMap {
		for whId, items := range whMp {
			if len(items) == 0 {
				continue
			}

			storeItemVo := &model.StoreItemForOrderVo{}
			storeItemVo.RedemptionItems = make([]*model.ActivitysVo, 0)
			storeItemVo.VoucherItems = make([]*model.UserVoucherRes, 0)
			storeItemVo.StoreId = storeId
			//storeItemVo.ActivityBase = activityBase

			for _, item := range items {
				// 为虚拟商品，有一个就是虚拟的
				if array.InArray(kinds, item.KindId) {
					storeItemVo.IsVirtual = true
				}

				storeItemVo.KindId = item.KindId
			}
			out.KindId = storeItemVo.KindId
			storeItemVo.Items = items
			if _, ok := out.Items[storeId]; !ok {
				out.Items[storeId] = make(map[int]*model.StoreItemForOrderVo)
			}
			out.Items[storeId][whId] = storeItemVo
		}
	}

	// 协议价优先级最高，直接覆盖其它价格即可
	errProtocol := service.StoreProtocolPrice().InjectForStoreOrder(ctx, out.Items)
	if errProtocol != nil {
		return nil, errProtocol
	}

	// 店铺信息
	for _, whMp := range out.Items {

		for whId, storeItemVo := range whMp {
			// 是否需要配送
			isDelivery := false
			if !g.IsEmpty(in.DeliveryTypeId) && in.DeliveryTypeId == consts.DeliveryTypeExpress {
				isDelivery = true
			}

			var productAmount, freightAmount, moneyAmount, moneyItemAmount, pointsAmount decimal.Decimal

			for _, item := range storeItemVo.Items {
				if in.Extra.OrderType == consts.OrderTypeSellerCreate {
					item.ItemSalePrice = item.SellerSpecifyPrice
				}
				productAmountSubtotal := decimal.NewFromFloat(item.ItemUnitPrice).Mul(decimal.NewFromFloat(item.CartQuantity))
				moneyItemAmountSubtotal := decimal.NewFromFloat(item.ItemSalePrice).Mul(decimal.NewFromFloat(item.CartQuantity))
				moneyAmountSubtotal := decimal.NewFromFloat(item.ItemSalePrice).Mul(decimal.NewFromFloat(item.CartQuantity))
				pointsAmountSubtotal := decimal.NewFromFloat(item.ItemUnitPoints).Mul(decimal.NewFromFloat(item.CartQuantity))

				item.ProductAmount, _ = productAmountSubtotal.Round(2).Float64()
				item.MoneyItemAmount, _ = moneyItemAmountSubtotal.Round(2).Float64()
				item.MoneyAmount, _ = moneyAmountSubtotal.Round(2).Float64()
				item.DiscountAmount, _ = productAmountSubtotal.Sub(moneyAmountSubtotal).Round(2).Float64()
				item.PointsAmount, _ = pointsAmountSubtotal.Round(2).Float64()
				// 汇总
				productAmount = productAmount.Add(decimal.NewFromFloat(item.ProductAmount))
				moneyItemAmount = moneyItemAmount.Add(decimal.NewFromFloat(item.MoneyItemAmount))
				moneyAmount = moneyAmount.Add(decimal.NewFromFloat(item.MoneyAmount))
				pointsAmount = pointsAmount.Add(decimal.NewFromFloat(item.PointsAmount))
			}

			// 是否需要配送地址
			if storeItemVo.IsVirtual {
				// todo 判断是否有需要上门服务，需要计算配送费
				isDelivery = false
			}
			// todo 本迭代不做运费
			isDelivery = false
			// 是否需要配送地址， 自提及虚拟到店服务，不需要配送地址。
			if isDelivery {
				// 计算运费
				// 如果没有配送地址，则忽略地址选择问题。
				if out.StoreDeliveryAddress != nil && !g.IsEmpty(out.StoreDeliveryAddress.SsCityId) {

					freightAmountFloat, errFreight := t.calTransportFreight(ctx, storeItemVo, out.StoreDeliveryAddress.SsCityId) // 配送检测
					if errFreight != nil {
						return nil, errFreight
					}

					freightAmount = decimal.NewFromFloat(freightAmountFloat)
				}
			}
			if in.Freight > 0 {
				freightAmount = freightAmount.Add(decimal.NewFromFloat(in.Freight))
			}
			moneyAmount = moneyAmount.Add(freightAmount)

			// 计算店铺订单金额
			storeItemVo.ProductAmount, _ = productAmount.Round(2).Float64()                   // 商品原价总价
			storeItemVo.MoneyItemAmount, _ = moneyItemAmount.Round(2).Float64()               // 单品优惠总价
			storeItemVo.MoneyAmount, _ = moneyAmount.Round(2).Float64()                       // 商品最终总价 MoneyItemAmount + freightAmount - VoucherAmount
			storeItemVo.FreightAmount, _ = freightAmount.Round(2).Float64()                   // 运费
			storeItemVo.DiscountAmount, _ = productAmount.Round(2).Sub(moneyAmount).Float64() // 订单优惠金额
			storeItemVo.PointsAmount, _ = pointsAmount.Round(2).Float64()                     // 订单积分抵扣金额

			out.Items[storeItemVo.StoreId][whId] = storeItemVo
		}
	}
	// 计算总订单金额
	for storeId := range out.Items {
		for whId := range out.Items[storeId] {
			out.OrderProductAmount, _ = decimal.NewFromFloat(out.OrderProductAmount).
				Add(decimal.NewFromFloat(out.Items[storeId][whId].ProductAmount)).Float64() // 商品原价总价

			out.OrderItemAmount, _ = decimal.NewFromFloat(out.OrderItemAmount).
				Add(decimal.NewFromFloat(out.Items[storeId][whId].MoneyItemAmount)).Float64() // 单品优惠总价

			out.OrderMoneyAmount, _ = decimal.NewFromFloat(out.OrderMoneyAmount).
				Add(decimal.NewFromFloat(out.Items[storeId][whId].MoneyAmount)).Float64() // 商品最终总价 MoneyItemAmount + freightAmount - VoucherAmount

			out.OrderFreightAmount, _ = decimal.NewFromFloat(out.OrderFreightAmount).
				Add(decimal.NewFromFloat(out.Items[storeId][whId].FreightAmount)).Float64() // 运费

			out.OrderDiscountAmount, _ = decimal.NewFromFloat(out.OrderDiscountAmount).
				Add(decimal.NewFromFloat(out.Items[storeId][whId].DiscountAmount)).Float64() // 订单优惠金额

			out.OrderPointsAmount, _ = decimal.NewFromFloat(out.OrderPointsAmount).
				Add(decimal.NewFromFloat(out.Items[storeId][whId].PointsAmount)).Float64() // 订单积分抵扣金额
		}
	}

	return out, err
}

// getStoreItemsMap 店铺商品分组
func (t *OrderCreateLogic) getStoreItemsMap(ctx context.Context, in *model.BuyerOrderAddInput) (map[uint]map[int][]*model.ProductItemForOrderVo, error) {
	itemIds := make([]uint64, 0, len(in.Items))
	for i := range in.Items {
		itemIds = append(itemIds, uint64(in.Items[i].ItemId))
	}
	errDao := dao.ProductItemUnit.Ctx(ctx).
		WhereIn(dao.ProductItemUnit.Columns().ItemId, itemIds).
		ScanList(&in.Items, "Unit", "UnitId")
	if errDao != nil {
		return nil, errDao
	}

	cartItemMp := make(map[uint64]*model.OrderCartItem)
	for i := range in.Items {
		cartItemMp[uint64(in.Items[i].ItemId)] = in.Items[i]
	}

	items, errGet := service.SellerProduct().GetSkuVoByIds(ctx, itemIds)
	if errGet != nil {
		return nil, errGet
	}

	for _, item := range items {
		if in.Extra.OrderType == consts.OrderTypeSellerCreate && item.StoreId != in.Extra.StoreId {
			return nil, gerror.NewCode(code.OrderCreateFail, "您没有权限购买该商品")
		}
		item.UnitId = cartItemMp[item.ItemId].UnitId
		if cartItemMp[item.ItemId].Unit != nil {
			item.ItemUnitPrice = cartItemMp[item.ItemId].Unit.UnitPrice
			item.ItemMarketPrice = cartItemMp[item.ItemId].Unit.UnitPrice
			item.ItemCostPrice = cartItemMp[item.ItemId].Unit.UnitPrice
			item.ItemSalePrice = cartItemMp[item.ItemId].Unit.UnitPrice
			item.UnitRate = cartItemMp[item.ItemId].Unit.UnitRate
		}
	}

	bindStoreIds, errStoreCustomer := service.StoreCustomer().GetSellerStoreIdsOfBuyerFromCtx(ctx)
	if errStoreCustomer != nil {
		return nil, errStoreCustomer
	}
	// 获取是否开启自动拆单
	setup, errSetup := t.getSplitOrderSetupMp(ctx, items)
	if errSetup != nil {
		return nil, errSetup
	}
	// 店铺分组
	storeItemsMap := make(map[uint]map[int][]*model.ProductItemForOrderVo)

	for i := range items {
		storeId := items[i].StoreId
		if in.Extra.OrderType == consts.OrderTypeBuyerCreate && !array.InArray(bindStoreIds, storeId) {
			return nil, gerror.NewCode(code.OrderCreateFail, "您没有权限购买该商品")
		}
		// 根据店铺分组数据
		if _, ok := storeItemsMap[storeId]; !ok {
			storeItemsMap[storeId] = make(map[int][]*model.ProductItemForOrderVo)
		}
		// 根据仓库分组数据
		wId := 0
		if setup[storeId] && in.Extra.OrderType != consts.OrderTypeSellerCreate {
			if len(items[i].WarehouseItem) == 1 {
				wId = items[i].WarehouseItem[0].WarehouseId
			}
		}
		if _, ok := storeItemsMap[storeId][wId]; !ok {
			storeItemsMap[storeId][wId] = make([]*model.ProductItemForOrderVo, 0)
		}

		checkoutItemVo := cartItemMp[items[i].ItemId]

		// 设置购物车商品数量
		items[i].CartId = uint64(checkoutItemVo.ItemId)
		items[i].CartQuantity = checkoutItemVo.CartQuantity
		items[i].SellerSpecifyPrice = checkoutItemVo.SellerSpecifyPrice
		items[i].UnitRate = checkoutItemVo.Unit.UnitRate

		storeItemsMap[storeId][wId] = append(storeItemsMap[storeId][wId], items[i])
	}

	return storeItemsMap, nil
}

// getSplitOrderSetupMp 获取是否开启自动拆单
func (t *OrderCreateLogic) getSplitOrderSetupMp(ctx context.Context, in []*model.ProductItemForOrderVo) (map[uint]bool, error) {
	ids := make([]uint, 0, len(in))
	out := make(map[uint]bool)
	for i := range in {
		ids = append(ids, in[i].StoreId)
		out[in[i].StoreId] = false
	}
	setup, err := service.StoreSetup().Find(ctx, &do.StoreSetupListInput{
		Where: do.StoreSetup{StoreId: ids},
	})
	if err != nil {
		return nil, err
	}
	for i := range setup {
		out[setup[i].StoreId] = setup[i].SplitOrder
	}
	return out, nil
}

// checkoutLevel 会员等级检测
func (t *OrderCreateLogic) checkoutLevel(ctx context.Context, activityUseLevel string, userLevelId uint) (out bool, err error) {
	if activityUseLevel != "" {
		userLevels := gconv.SliceInt(gstr.Split(activityUseLevel, ","))
		if len(userLevels) > 0 {
			sort.Ints(userLevels)
			userLevelList, err := dao.UserLevel.List(ctx, &do.UserLevelListInput{Where: do.UserLevel{UserLevelId: userLevels}})
			if err != nil {
				return false, gerror.New("等级信息不存在！")
			}

			if !array.InArray(userLevels, userLevelId) {
				names := array.Column(userLevelList, "UserLevelName")
				return false, gerror.New(fmt.Sprintf("活动商品会员等级为 %s ，用户等级未达到", gstr.JoinAny(names, "、")))
			}
		}
	}

	return
}

// calTransportFreight 计算运费
func (t *OrderCreateLogic) calTransportFreight(ctx context.Context, storeItemVo *model.StoreItemForOrderVo, districtId uint) (out float64, err error) {
	// 运费模板商品数量
	ttQuantityMap := make(map[uint]float64)
	ttIds := make([]uint, 0, len(storeItemVo.Items))

	// 处理 ttIdsMap
	for _, item := range storeItemVo.Items {
		if _, ok := ttQuantityMap[item.TransportTypeId]; !ok {
			ttQuantityMap[item.TransportTypeId] = item.CartQuantity
		} else {
			ttQuantityMap[item.TransportTypeId] += item.CartQuantity
		}
		if !g.IsEmpty(item.TransportTypeId) {
			ttIds = append(ttIds, item.TransportTypeId)
		}
	}
	if len(ttIds) == 0 {
		return 0, gerror.New("商品运费设置有误！请联系商家检查商品设置！")
	}
	// 判断运费方式，如果发现同一个订单计费模式不一致，报错，禁止下单。
	tts, errStoreTransportType := dao.StoreTransportType.Gets(ctx, ttIds)
	if errStoreTransportType != nil {
		return 0, errStoreTransportType
	}
	ttPricingMethodMp := make(map[uint]struct{})
	ttMp := make(map[uint]*entity.StoreTransportType)

	for _, tt := range tts {
		ttPricingMethodMp[tt.TransportTypePricingMethod] = struct{}{}
		ttMp[tt.TransportTypeId] = tt
	}

	if len(ttPricingMethodMp) > 1 {
		return 0, gerror.New("所选商品运费模式不统一，请拆分下单！")
	}

	// 运费
	freight := decimal.NewFromFloat(0)
	freightFreeAmountMax := decimal.NewFromFloat(0)
	noDeliveryMp := make(map[uint]struct{}, len(ttIds))
	// 按件计费
	for _, ttId := range ttIds {
		if _, ok := ttMp[ttId]; !ok {
			return 0, gerror.New("商品运费设置有误！请联系商家检查商品设置！")
		}
		// 此处免运费，传递的是 transportType 中的设置。

		quantity := ttQuantityMap[ttId]
		freightFreeAmountMax = decimal.Max(freightFreeAmountMax, decimal.NewFromFloat(ttMp[ttId].TransportTypeFreightFree))

		data, errCalFreight := service.StoreTransportType().CalFreight(
			ctx, ttId, districtId, quantity, storeItemVo.MoneyItemAmount, ttMp[ttId].TransportTypeFreightFree,
		)

		if errCalFreight != nil {
			return 0, errCalFreight
		}

		if !data.CanDelivery {
			// 配送不到这个区域，提示删除商品
			noDeliveryMp[ttId] = struct{}{}
		} else {
			freight = freight.Add(decimal.NewFromFloat(data.Freight))
		}
	}

	// 配送区域无货设置；
	if len(noDeliveryMp) > 0 {
		for _, itemRow := range storeItemVo.Items {
			// 配送区域库存问题。
			if _, ok := noDeliveryMp[itemRow.TransportTypeId]; ok {
				itemRow.IsOos = true
			}
		}
	}

	if decimal.NewFromFloat(storeItemVo.MoneyItemAmount).Cmp(freightFreeAmountMax) < 0 {
		storeItemVo.FreightFreeBalance, _ = freightFreeAmountMax.Sub(decimal.NewFromFloat(storeItemVo.MoneyItemAmount)).Abs().Float64()
	} else {
		storeItemVo.FreightFreeBalance = 0
	}

	out, _ = freight.Float64()

	return out, err
}

// getOrderDetail 获取订单详情
func (t *OrderCreateLogic) injectOrderExtra(ctx context.Context, out *model.OrderAddDetail, in *model.BuyerOrderAddInput) error {
	out.Buyer = &entity.UserInfo{}
	out.BuyerStore = &entity.StoreBase{}
	out.Seller = &entity.UserInfo{}
	out.SellerStore = &entity.StoreBase{}
	out.Employee = &entity.UserInfo{}
	if in.Extra.OrderType == consts.OrderTypeBuyerCreate {
		userInfo, errUserInfo := dao.UserInfo.Get(ctx, in.Extra.BuyerId)
		if errUserInfo != nil {
			return errUserInfo
		}
		if g.IsEmpty(userInfo) {
			return gerror.NewCode(code.UserNoExists)
		}

		out.Buyer = userInfo
		//买家是否开店
		storeBase, errStoreBase := service.StoreBase().Get(ctx, in.Extra.BuyerStoreId)
		if errStoreBase != nil {
			return errStoreBase
		}
		if g.IsEmpty(storeBase) {
			return gerror.NewCode(code.StoreNoExists)
		}
		out.BuyerStore = storeBase

		deliveryAddress, errDeliveryAddress := t.getDeliveryAddress(ctx, in.Extra.BuyerStoreId, uint(in.UdId))
		if errDeliveryAddress != nil {
			return errDeliveryAddress
		}
		out.StoreDeliveryAddress = deliveryAddress
	} else {
		userInfo, errUserInfo := dao.UserInfo.Get(ctx, in.Extra.SellerId)
		if errUserInfo != nil {
			return errUserInfo
		}
		if g.IsEmpty(userInfo) {
			return gerror.NewCode(code.UserNoExists, "制单人不存在")
		}
		out.Seller = userInfo

		storeBase, errStoreBase := service.StoreBase().Get(ctx, in.Extra.StoreId)
		if errStoreBase != nil {
			return errStoreBase
		}
		if g.IsEmpty(storeBase) {
			return gerror.NewCode(code.StoreNoExists, "供应商不存在")
		}
		out.SellerStore = storeBase

		storeBase, errStoreBase = service.StoreBase().Get(ctx, in.Extra.BuyerStoreId)
		if errStoreBase != nil {
			return errStoreBase
		}
		if g.IsEmpty(storeBase) {
			return gerror.NewCode(code.StoreNoExists, "客户不存在")
		}
		out.BuyerStore = storeBase

		if in.Extra.EmployeeId > 0 {
			userInfo, errUserInfo = dao.UserInfo.Get(ctx, in.Extra.EmployeeId)
			if errUserInfo != nil {
				return errUserInfo
			}
			if g.IsEmpty(userInfo) {
				return gerror.NewCode(code.UserNoExists, "业务员不存在")
			}
			out.Employee = userInfo
		}

		if in.Extra.IsUpdateAddress {
			if g.IsEmpty(in.UdId) {
				return gerror.NewCode(code.OrderCreateFail, "请选择配送地址！")
			}

			deliveryAddress, errDeliveryAddress := t.getCustomerDeliveryAddress(ctx, in.Extra.StoreId, in.Extra.BuyerStoreId, uint(in.UdId))
			if errDeliveryAddress != nil {
				return errDeliveryAddress
			}
			out.StoreDeliveryAddress = deliveryAddress
		}
	}
	return nil
}

// getDeliveryAddress 获取配送地址
func (t *OrderCreateLogic) getDeliveryAddress(ctx context.Context, storeId, udId uint) (*entity.StoreShippingAddress, error) {
	defaultAddress, err := dao.StoreShippingAddress.FindOne(ctx, &do.StoreShippingAddressListInput{
		Where: do.StoreShippingAddress{
			StoreId: storeId,
			SsId:    udId,
			SsType:  consts.SS_TYPE_DELIVERY,
		},
	})
	if err != nil {
		return nil, err
	}
	if defaultAddress == nil {
		return nil, gerror.NewCode(code.OrderCreateFail, "请选择配送地址！")
	}
	return defaultAddress, nil
}

// getCustomerDeliveryAddress 获取客户配送地址
func (t *OrderCreateLogic) getCustomerDeliveryAddress(ctx context.Context, storeId, buyerStoreId, udId uint) (*entity.StoreShippingAddress, error) {
	defaultAddress, err := dao.StoreShippingAddress.FindOne(ctx, &do.StoreShippingAddressListInput{
		Where: do.StoreShippingAddress{
			StoreId:    storeId,
			CustomerId: buyerStoreId,
			SsType:     consts.SS_TYPE_CUSTOMER_DELIVERY,
			SsId:       udId,
		},
	})
	if err != nil {
		return nil, err
	}
	if defaultAddress == nil {
		return nil, gerror.NewCode(code.OrderCreateFail, "请选择配送地址！")
	}
	return defaultAddress, nil
}

// getVoucher 获取优惠券
func (t *OrderCreateLogic) getVoucher(ctx context.Context, userId uint) *model.UserVoucherListOutput {
	now := gtime.Now()
	var ext = []*ml.WhereExt{{
		Column: dao.UserVoucher.Columns().VoucherStartDate,
		Val:    now,
		Symbol: ml.GE,
	}, {
		Column: dao.UserVoucher.Columns().VoucherEndDate,
		Val:    now,
		Symbol: ml.LE,
	}}

	userVoucherListInput := &do.UserVoucherListInput{
		BaseList: ml.BaseList{Page: 1,
			Size:     consts.MAX_LIST_NUM,
			WhereExt: ext,
			Sidx:     dao.UserVoucher.Columns().UserVoucherTime,
			Sort:     "DESC"},
		Where: do.UserVoucher{
			UserId:         userId,
			VoucherStateId: consts.VOUCHER_STATE_UNUSED,
		},
	}

	userVoucherPage, _ := service.UserVoucher().GetList(ctx, userVoucherListInput)
	return userVoucherPage
}

type PointsAmountRes struct {
	OrderNeedPayPointsAmount decimal.Decimal
	OrderResourceExt1        decimal.Decimal
	OrderResourceExt1Use     decimal.Decimal
	UsePoint                 bool
}

// checkPointsAmount 检查积分
func (t *OrderCreateLogic) checkNeedPointsAmount(ctx context.Context, in *model.BuyerOrderAddInput, userResource *entity.UserResource) (*PointsAmountRes, error) {
	res := &PointsAmountRes{
		OrderNeedPayPointsAmount: decimal.NewFromFloat(in.Detail.OrderPointsAmount),
		OrderResourceExt1:        decimal.NewFromInt(0),
		OrderResourceExt1Use:     decimal.NewFromInt(0),
		UsePoint:                 false,
	}

	if !g.IsEmpty(res.OrderNeedPayPointsAmount) {
		res.OrderResourceExt1 = res.OrderNeedPayPointsAmount

		if userResource != nil {
			userPoints := decimal.NewFromFloat(userResource.UserPoints)

			if userPoints.Cmp(res.OrderNeedPayPointsAmount) >= 0 {
				res.OrderResourceExt1Use = res.OrderResourceExt1
			} else {
				pointsVaueRate := decimal.NewFromFloat(service.ConfigBase().GetFloat(ctx, "points_vaue_rate", 0))

				if pointsVaueRate.Cmp(decimal.NewFromFloat(0)) <= 0 {
					res.OrderResourceExt1Use = decimal.NewFromInt(0)
					return nil, gerror.New("积分价值配置有误，无法下单！")
				} else {
					res.OrderResourceExt1Use = userPoints
				}
			}
		}

		if res.OrderResourceExt1Use.Cmp(decimal.NewFromInt(0)) >= 0 {
			desc := fmt.Sprintf("%s 积分兑换", res.OrderResourceExt1Use)

			pts, _ := res.OrderResourceExt1Use.Neg().Float64()

			pointsVo := &model.UserPointsVo{
				UserId:        uint(in.Detail.UserId),
				Points:        pts,
				PointsTypeId:  consts.POINTS_TYPE_EXCHANGE_PRODUCT,
				PointsLogDesc: desc,
			}

			_, errPoint := service.UserResource().Points(ctx, pointsVo)

			if errPoint != nil {
				return nil, errPoint
			}

			res.UsePoint = true
		}
	}
	return res, nil
}

type SpAmountRes struct {
	OrderNeedSpAmount    decimal.Decimal
	OrderResourceExt2    decimal.Decimal
	OrderResourceExt2Use decimal.Decimal
}

// checkOrderInfo 检查订单信息
func (t *OrderCreateLogic) checkOrderInfo(ctx context.Context, in *model.BuyerOrderAddInput) error {
	kinds := map[uint]struct{}{
		consts.PRODUCT_KIND_FUWU: struct{}{},
		consts.PRODUCT_KIND_CARD: struct{}{},
		consts.PRODUCT_KIND_EDU:  struct{}{},
	}
	kindIds := make(map[uint]struct{})
	itemsNum := 0

	orderNum := 0
	// 判断库存是否可以下单
	for _, whMp := range in.Detail.Items {
		for _, storeItem := range whMp {
			orderNum++
			for _, itemTmpRow := range storeItem.Items {
				itemsNum++
				// 判断下单数量必须大于0
				if itemTmpRow.CartQuantity <= 0 {
					return gerror.NewCodef(code.OrderCreateFail, "商品: %s 购买数量必须大于： %d", itemTmpRow.ProductName, 0)
				}
				// 0元主商品，不可以下单
				if itemTmpRow.ItemSalePrice < 0 {
					return gerror.NewCodef(code.OrderCreateFail, "商品: %s 总价小于0，不可以下单，请联系商家！", itemTmpRow.ProductName)
				}
				// 直接判断库存
				// 单位转换
				cartQuantity := itemTmpRow.CartQuantity * itemTmpRow.UnitRate
				if itemTmpRow.AvailableQuantity < cartQuantity && itemTmpRow.KindId != consts.PRODUCT_KIND_EDU {
					return gerror.NewCodef(code.OrderCreateFail, "商品: %s 库存不足！当前可购买：%v", itemTmpRow.ProductName, itemTmpRow.AvailableQuantity)
				}

				if itemTmpRow.IsOos {
					return gerror.NewCodef(code.OrderCreateFail, "商品: %s 不在可售区域", itemTmpRow.ProductName)
				}

				if !itemTmpRow.IsOnSale {
					g.Log().Debug(ctx, itemTmpRow)
					return gerror.NewCodef(code.OrderCreateFail, "商品: %s 不可销售", itemTmpRow.ProductName)
				}

				kindIds[itemTmpRow.KindId] = struct{}{}
			}
		}
	}
	if in.Extra.OrderType == consts.OrderTypeSellerCreate {
		if orderNum > 1 {
			return gerror.NewCode(code.OrderCreateFail, "供应商订单参数异常")
		}
	}
	// 类型判断
	if len(kindIds) > 1 {
		return gerror.NewCode(code.OrderCreateFail, "可以购买同一种类商品")
	}

	for k := range kindIds {
		if _, ok := kinds[k]; ok {
			if itemsNum > 1 {
				return gerror.NewCode(code.OrderCreateFail, "服务类商品每单只可以购买一种商品")
			}
		}
	}
	return nil
}

// saveOrderDeliveryAddress 保存用户配送地址
func (t *OrderCreateLogic) saveOrderDeliveryAddress(ctx context.Context, in *model.BuyerOrderAddInput, orderId string) error {
	if !in.Extra.IsUpdateAddress {
		return nil
	}
	if in.Detail.StoreDeliveryAddress == nil {
		return gerror.NewCode(code.OrderCreateFail, "订单配送地址不能为空")
	}
	address := in.Detail.StoreDeliveryAddress
	delivery := &do.OrderDeliveryAddress{
		OrderId:      orderId,
		DaName:       address.SsName,
		DaIntl:       address.SsIntl,
		DaMobile:     address.SsMobile,
		DaTelephone:  address.SsTelephone,
		DaProvinceId: address.SsProvinceId,
		DaProvince:   address.SsProvince,
		DaCityId:     address.SsCityId,
		DaCity:       address.SsCity,
		DaCountyId:   address.SsCountyId,
		DaCounty:     address.SsCounty,
		DaAddress:    address.SsAddress,
		DaPostalcode: address.SsPostalcode,
		DaTagName:    address.SsTagName,
		DaTime:       gtime.Now(),
		DaLongitude:  address.SsLongitude,
		DaLatitude:   address.SsLatitude,
	}

	_, errOrderDeliveryAddress := service.OrderDeliveryAddress().Save(ctx, delivery)
	if errOrderDeliveryAddress != nil {
		g.Log().Error(ctx, errOrderDeliveryAddress)
		return gerror.NewCode(code.OrderCreateFail, "保存订单配送地址数据失败")
	}
	return nil
}

// saveStoreInvoice 保存订单发票信息
func (t *OrderCreateLogic) saveStoreInvoice(ctx context.Context, in *model.BuyerOrderAddInput, orderId string, orderBase *do.OrderBase, orderInfo *do.OrderInfo) error {
	if g.IsEmpty(in.InvoiceId) {
		return nil
	}
	storeInvoice, err := service.StoreInvoice().Get(ctx, in.InvoiceId)
	if err != nil {
		g.Log().Error(ctx, err)
		return gerror.NewCode(code.OrderCreateFail, "保存订单发票信息数据失败")
	}
	if storeInvoice == nil {
		return gerror.NewCode(code.OrderCreateFail, "发票信息不存在")
	}
	orderInvoice := &do.OrderInvoice{
		OrderInvoiceId:        nil,
		OrderId:               orderId,
		UserId:                orderBase.BuyerId,
		StoreId:               orderBase.StoreId,
		InvoiceAmount:         orderBase.OrderPaymentAmount,
		InvoiceContent:        orderInfo.OrderTitle,
		InvoiceTitle:          storeInvoice.InvoiceTitle,
		InvoiceCompanyCode:    storeInvoice.InvoiceCompanyCode,
		InvoiceIsCompany:      storeInvoice.InvoiceIsCompany,
		InvoiceIsElectronic:   storeInvoice.InvoiceIsElectronic,
		InvoiceType:           storeInvoice.InvoiceType,
		InvoiceStatus:         0,
		InvoiceImg:            nil,
		InvoiceDatetime:       nil,
		InvoiceAddress:        storeInvoice.InvoiceAddress,
		InvoicePhone:          storeInvoice.InvoicePhone,
		InvoiceBankname:       storeInvoice.InvoiceBankname,
		InvoiceBankaccount:    storeInvoice.InvoiceBankaccount,
		InvoiceContactName:    storeInvoice.InvoiceContactName,
		InvoiceContactArea:    storeInvoice.InvoiceContactArea,
		InvoiceContactAddress: storeInvoice.InvoiceAddress,
		UserIntl:              in.Detail.Buyer.UserIntl,
		UserMobile:            in.Detail.Buyer.UserMobile,
		UserEmail:             in.Detail.Buyer.UserEmail,
		OrderIsPaid:           in.Detail.IsPaid,
		InvoiceTime:           time.Now(),
		InvoiceCancel:         0,
	}

	if _, errOrderInvoice := service.OrderInvoice().Add(ctx, orderInvoice); errOrderInvoice != nil {
		g.Log().Error(ctx, errOrderInvoice)
		return gerror.NewCode(code.OrderCreateFail, "保存订单发票信息数据失败")
	}
	return nil
}

// getOrderTitle 获取订单标题
func (t *OrderCreateLogic) getOrderTitle(ctx context.Context, in []*model.ProductItemForOrderVo) string {
	itemsList := make([]string, 0)
	for _, item := range in {
		itemsList = append(itemsList, item.ProductName)
	}
	orderTitle := gstr.JoinAny(itemsList, "|")

	//// 计算字符串的字符数
	//charCount := utf8.RuneCountInString(orderTitle)
	//
	//// 计算截取的长度
	//cutLen := int(math.Min(float64(charCount), 100))
	//
	//// 将字符串转换为 []rune 类型
	//runes := []rune(orderTitle)
	//
	//// 截取字符串
	//cutStr := string(runes[:cutLen])

	return orderTitle
}

// Preview 预览
func (t *OrderCreateLogic) addOrderStateLog(ctx context.Context, orderId string, orderStateId uint) error {
	_, err := dao.OrderStateLog.Add(ctx, &do.OrderStateLog{
		OrderId:         orderId,
		OrderStateId:    orderStateId,
		OrderStatePreId: 0,
		OrderStateType:  "createOrder",
		OrderStateTime:  gtime.Now(),
		UserId:          service.BizCtx().GetUser(ctx).UserId,
		UserAccount:     service.BizCtx().GetUser(ctx).UserAccount,
		OrderStateNote:  "创建订单",
	})
	return err
}

// addNote 添加备注和留言
func (t *OrderCreateLogic) addNote(ctx context.Context, orderId string, in *model.BuyerOrderAddInput) error {
	if in.Extra.OrderType == consts.OrderTypeSellerCreate {
		if g.IsEmpty(in.Remark) {
			return nil
		}

		input := do.OrderNote{
			ObjId:       orderId,
			StoreId:     in.Extra.StoreId,
			UserId:      in.Extra.SellerId,
			UserAccount: in.Detail.Seller.UserNickname,
			Note:        in.Remark,
			NoteType:    consts.NoteTypeOrderRemark,
		}
		_, errSrv := service.OrderNote().Add(ctx, &input)
		return errSrv
	} else {
		if g.IsEmpty(in.Message) {
			return nil
		}

		input := do.OrderNote{
			ObjId:       orderId,
			StoreId:     in.Extra.BuyerStoreId,
			UserId:      in.Extra.BuyerId,
			UserAccount: in.Detail.Buyer.UserNickname,
			Note:        in.Message,
			NoteType:    consts.NoteTypeOrderMsg,
		}
		_, errSrv := service.OrderNote().Add(ctx, &input)
		return errSrv
	}
}

// genOrderId 生成订单号
func (t *OrderCreateLogic) genOrderId(ctx context.Context, in *model.BuyerOrderAddInput) string {
	if in.Extra.OrderType == consts.OrderTypeSellerCreate && in.Extra.OrderId != "" {
		return in.Extra.OrderId
	}
	return service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeOrder)
}

// getOrderStateCfg 获取订单状态
func (t *OrderCreateLogic) getOrderStateCfg(ctx context.Context, in *model.BuyerOrderAddInput, storeId uint) (uint, []uint, error) {
	stateProcess, errGetOrderStateProcess := service.OrderInfo().GetOrderStateProcess(ctx, storeId)
	if errGetOrderStateProcess != nil {
		return 0, nil, errGetOrderStateProcess
	}
	// 如果不需要客户支付，跳到下一个状态
	if !in.Extra.IsNeedCustomerPay && stateProcess[0] == consts.ORDER_STATE_WAIT_PAY {
		stateProcess = stateProcess[1:]
	}

	return stateProcess[0], stateProcess, nil
}

// Preview 预览
func (t *OrderCreateLogic) Preview(ctx context.Context, in *model.BuyerOrderAddInput) (*model.OrderAddOutput, error) {

	detail, errDetail := t.getOrderDetail(ctx, in)
	if errDetail != nil {
		return nil, errDetail
	}
	in.Detail = detail

	// 判断库存是否可以下单
	if errCheckOrderInfo := t.checkOrderInfo(ctx, in); errCheckOrderInfo != nil {
		return nil, errCheckOrderInfo
	}

	orderAddOutput := &model.OrderAddOutput{
		OrderProductAmount:  in.Detail.OrderProductAmount,
		OrderItemAmount:     in.Detail.OrderItemAmount,
		OrderFreightAmount:  in.Detail.OrderFreightAmount,
		OrderDiscountAmount: in.Detail.OrderDiscountAmount,
		OrderMoneyAmount:    in.Detail.OrderMoneyAmount,
		OrderPointsAmount:   in.Detail.OrderPointsAmount,
		IsPaid:              in.Detail.IsPaid,
		OrderIds:            []string{},
	}

	return orderAddOutput, nil
}

// Create 新增订单
func (t *OrderCreateLogic) Create(ctx context.Context, in *model.BuyerOrderAddInput) (*model.OrderAddOutput, error) {
	detail, errDetail := t.getOrderDetail(ctx, in)
	if errDetail != nil {
		return nil, errDetail
	}
	in.Detail = detail
	now := gtime.Now()

	var cartIds []uint64
	orderIdRow := make([]string, 0)
	categoryRateRow := make(map[uint]float64)

	// 判断库存是否可以下单
	if errCheckOrderInfo := t.checkOrderInfo(ctx, in); errCheckOrderInfo != nil {
		return nil, errCheckOrderInfo
	}
	orderToActivityMp := make(map[string]int64, len(in.Detail.Items))

	//开启事务
	errTx := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, whMp := range in.Detail.Items {
			for _, storeItemVo := range whMp {
				// 判断库存是否可以下单
				itemsList := storeItemVo.Items
				//订单编号每次新取
				orderId := t.genOrderId(ctx, in)
				if storeItemVo.Activities != nil {
					orderToActivityMp[orderId] = storeItemVo.Activities.ActId
				}
				orderStateId, stateProcess, errGetOrderStateProcess := t.getOrderStateCfg(ctx, in, storeItemVo.StoreId)
				if errGetOrderStateProcess != nil {
					return errGetOrderStateProcess
				}

				// 保存用户配送地址
				errUserDeliveryAddress := t.saveOrderDeliveryAddress(ctx, in, orderId)
				if errUserDeliveryAddress != nil {
					return errUserDeliveryAddress
				}

				// 1、订单基础表
				orderBase := &do.OrderBase{
					OrderId:            orderId,
					OrderTime:          now,
					OrderProductAmount: storeItemVo.ProductAmount,
					OrderPaymentAmount: storeItemVo.MoneyAmount,
					BuyerId:            in.Detail.Buyer.UserId,
					BuyerNickname:      in.Detail.Buyer.UserNickname,
					BuyerStoreId:       in.Detail.BuyerStore.StoreId,
					StoreId:            storeItemVo.StoreId,
					StoreName:          in.Detail.SellerStore.StoreName,
					SellerId:           in.Extra.SellerId,
					SellerNickname:     in.Detail.Seller.UserNickname,
					EmployeeId:         in.Extra.EmployeeId,
					EmployeeNickname:   in.Detail.Employee.UserNickname,
					OrderStateId:       orderStateId,
				}
				// 订单基础信息保存
				if _, errOrderBase := dao.OrderBase.Save(ctx, orderBase); errOrderBase != nil {
					g.Log().Error(ctx, errOrderBase)
					return gerror.NewCode(code.OrderCreateFail, "保存订单信息失败！")
				}

				// 2、订单信息保存处理
				orderTitle := t.getOrderTitle(ctx, storeItemVo.Items)
				orderInfo := &do.OrderInfo{
					OrderId:              orderId,
					OrderTitle:           orderTitle,
					BuyerId:              in.Detail.Buyer.UserId,
					BuyerStoreId:         in.Detail.BuyerStore.StoreId,
					StoreId:              storeItemVo.StoreId,
					SubsiteId:            0,
					KindId:               in.Detail.KindId,
					OrderLockStatus:      false,
					OrderIsSettlemented:  false,
					CreateTime:           now.UnixNano() / int64(time.Millisecond),
					OrderBuyerHidden:     false,
					OrderShopHidden:      false,
					PaymentTypeId:        in.PaymentTypeId,
					OrderStateId:         orderStateId,
					UpdateTime:           now.UnixNano() / int64(time.Millisecond),
					OrderIsReview:        false,
					OrderFinanceReview:   false,
					OrderIsReceived:      consts.ORDER_RECEIVE_STATE_NO,
					OrderIsPaid:          consts.ORDER_PAID_STATE_NO,
					OrderIsOut:           consts.ORDER_PICKING_STATE_NO,
					OrderIsShipped:       consts.ORDER_SHIPPED_STATE_NO,
					DeliveryTypeId:       in.DeliveryTypeId,
					ExpectedDeliveryTime: in.DeliveryTime,
					OrderIsOffline:       false,
					CartTypeId:           1,
					StoreIsSelfsupport:   true,
					StoreType:            1,
					StateProcess:         gconv.String(stateProcess),
					SrcOrderId:           in.Extra.SrcOrderId,
					OrderType:            in.Extra.OrderType,
					PaymentFormId:        1,
					CreditRepayStatus:    consts.ORDER_CREDIT_REPAY_STATUS_NO,
					SuggestWarehouseId:   in.WarehouseId,
				}
				// 供应商代下单，需要客户支付，支付方式未定
				if in.Extra.IsNeedCustomerPay && in.Extra.OrderType == consts.OrderTypeSellerCreate &&
					decimal.NewFromFloat(storeItemVo.MoneyAmount).GreaterThan(decimal.NewFromFloat(0)) {
					orderInfo.PaymentTypeId = 0
				}
				// 订单基本info信息保存
				if _, errOrderInfo := dao.OrderInfo.Save(ctx, orderInfo); errOrderInfo != nil {
					g.Log().Error(ctx, errOrderInfo)
					return gerror.NewCode(code.OrderCreateFail, "保存订单信息失败")
				}
				// 添加备注和留言
				if errOrderNote := t.addNote(ctx, orderId, in); errOrderNote != nil {
					return errOrderNote
				}

				orderData := &do.OrderData{
					OrderId:                orderId,                      // 订单编号
					OrderAdjustFee:         0,                            // 手工调整费用店铺优惠
					OrderItemAmount:        storeItemVo.MoneyItemAmount,  // 商品总价格/商品金额, 不包含运费
					OrderPointsFee:         storeItemVo.PointsAmount,     // 积分抵扣费用
					OrderDiscountAmount:    storeItemVo.DiscountAmount,   // 折扣价格/优惠总金额
					OrderShippingFeeAmount: storeItemVo.FreightAmount,    // 运费价格/运费金额
					OrderShippingFee:       storeItemVo.FreightAmount,    // 实际运费金额-卖家可修改
					BuyerMobile:            in.Detail.Buyer.UserMobile,   // 买家手机号
					BuyerContacter:         in.Detail.Buyer.UserNickname, // 买家姓名
				}
				// 保存订单发票信息数据
				if errStoreInvoice := t.saveStoreInvoice(ctx, in, orderId, orderBase, orderInfo); errStoreInvoice != nil {
					return errStoreInvoice
				}

				// 店铺商品信息item_rows
				itemRows := make([]*do.OrderItem, 0, len(itemsList))
				itemInfoRows := make([]*do.OrderItemInfo, 0, len(itemsList))
				for _, item := range itemsList {
					cartId := item.CartId

					if !g.IsEmpty(cartId) {
						cartIds = append(cartIds, cartId)
					}

					if !item.IsOnSale {
						return gerror.NewCodef(code.OrderCreateFail, "商品：%s 已经下架，不可下单", item.ItemName)
					}

					itemRow := &do.OrderItem{}

					itemRow.OrderId = orderId
					itemRow.BuyerId = in.Detail.Buyer.UserId            // 买家user_id  冗余
					itemRow.BuyerStoreId = in.Detail.BuyerStore.StoreId // 买家店铺Id
					itemRow.StoreId = storeItemVo.StoreId               // 店铺Id
					itemRow.ProductId = item.ProductId                  // 产品id
					itemRow.ProductName = item.ProductName              // 产品名称
					itemRow.ItemId = item.ItemId                        // 货品id
					itemRow.UnitId = item.UnitId                        // 单位ID
					itemRow.ItemSrcId = item.ItemSrcId                  // 货品id
					itemRow.ItemName = item.ItemName                    // 商品名称
					itemRow.OrderItemFile = ""                          // 订单附件
					itemRow.CategoryId = item.CategoryId                // 商品对应的类目Id

					itemRow.ItemCostPrice = item.ItemCostPrice      // 成本价
					itemRow.ItemUnitPrice = item.ItemUnitPrice      // 商品价格单价
					itemRow.ItemUnitPoints = item.ItemUnitPoints    // 商品价格单价
					itemRow.ItemUnitSp = 0                          // 商品价格单价
					itemRow.OrderItemSalePrice = item.ItemSalePrice // 商品实际成交价单价

					itemRow.OrderItemQuantity = item.CartQuantity              // 商品数量
					itemRow.OrderItemInventoryLock = item.ProductInventoryLock // 锁库存时机
					itemRow.OrderItemImage = item.ProductImage                 // 商品图片
					itemRow.OrderItemReturnNum = 0                             // 退货数量
					itemRow.OrderItemAmount = item.MoneyAmount                 // 商品实际总金额 =  item_sale_price * goods_quantity
					// itemRow.OrderItemDiscountAmount = item.DiscountAmount      // 优惠金额  负数
					// itemRow.OrderItemAdjustFee = 0 // 手工调整金额 负数
					// itemRow.OrderItemPointsFee = 0 // 积分抵扣金额 负数
					itemRow.OrderItemPaymentAmount = item.MoneyAmount // 实付金额 : goods_payment_amount =  goods_amount + goods_discount_amount + goods_adjust_fee + goods_point_fee
					itemRow.OrderItemEvaluationStatus = 0             // 评价状态: 0-未评价;1-已评价
					itemRow.OrderItemVoucher = item.ItemVoucher       // 均分优惠券
					itemRow.OrderItemConfirmStatus = true             // 默认用户审核

					// 根据分类获取category_commission_rate
					if item.KindId != consts.PRODUCT_KIND_EDU {
						if _, exists := categoryRateRow[item.CategoryId]; exists {
						} else {
							//categoryRow, _ := service.ProductCategory().Get(ctx, item.CategoryId)
							//categoryRateRow[item.CategoryId] = categoryRow.CategoryCommissionRate
						}
					}
					// 允许分销
					itemRow.OrderItemCommissionRate = 0
					itemRow.OrderItemCommissionFee = decimal.Zero // 分佣金

					// start 判断增加冻结库存
					if item.ProductInventoryLock == consts.PT_INVENTORY_ORDER_LOCK {
						unitRate, errUnitRate := service.ProductItemUnit().GetSkuUnitRate(ctx, item.ItemId, item.UnitId)
						if errUnitRate != nil {
							return errUnitRate
						}
						if num, _ := service.ProductItem().LockSkuStock(ctx, item.ItemId, item.CartQuantity*unitRate); num == 0 {
							return gerror.NewCodef(code.OrderCreateFail, "更改: %d 冻结库存失败!", item.ItemId)
						}
					}
					itemRows = append(itemRows, itemRow)
				}
				// 检查活动价格是否设置正确
				for _, itemRow := range itemRows {
					if itemRow.OrderItemPaymentAmount.(float64) < 0 {
						return gerror.NewCode(code.OrderCreateFail, "活动价格设置有误")
					}
				}

				// 保存订单信息数据
				if _, errOrderItem := service.OrderItem().Saves(ctx, itemRows); errOrderItem != nil {
					g.Log().Error(ctx, errOrderItem)
					return gerror.NewCode(code.OrderCreateFail, "保存订单信息失败")
				}

				itemInfoList, errInfoList := service.OrderItem().MakeItemInfo(ctx, orderId)
				if errInfoList != nil {
					return errInfoList
				}
				for _, item := range itemInfoList {
					itemInfoRows = append(itemInfoRows, &do.OrderItemInfo{
						OrderItemId: item.OrderItemId,
						ItemUnit:    item.ItemUnit,
						SkuSpec:     item.SkuSpec,
						UnitName:    item.UnitName,
					})
				}
				// 保存订单ItemInfo信息数据
				if _, errOrderItemInfo := service.OrderItemInfo().Saves(ctx, itemInfoRows); errOrderItemInfo != nil {
					g.Log().Error(ctx, errOrderItemInfo)
					return gerror.NewCode(code.OrderCreateFail, "保存订单信息失败")
				}
				if err := t.addOrderStateLog(ctx, orderId, orderStateId); err != nil {
					g.Log().Error(ctx, err)
					return gerror.NewCode(code.OrderCreateFail, "保存订单状态记录失败")
				}

				// 平台交易佣金
				var commissionFee decimal.Decimal
				for _, itemRow := range itemRows {
					commissionFee = commissionFee.Add(itemRow.OrderItemCommissionFee.(decimal.Decimal))
				}

				orderIdRow = append(orderIdRow, orderId)

				consumeTradeRow := &do.ConsumeTrade{
					OrderId:                  orderId,
					BuyerId:                  in.Detail.Buyer.UserId,
					BuyerStoreId:             in.Detail.BuyerStore.StoreId,
					SellerId:                 0,
					StoreId:                  storeItemVo.StoreId,
					SubsiteId:                0,
					TradeIsPaid:              consts.ORDER_PAID_STATE_NO,
					TradeTypeId:              consts.TRADE_TYPE_SHOPPING,
					PaymentChannelId:         0,
					TradeModeId:              2,
					OrderPaymentAmount:       storeItemVo.MoneyAmount,
					OrderCommissionFee:       commissionFee,
					TradePaymentAmount:       storeItemVo.MoneyAmount,
					TradePaymentMoney:        0,
					TradePaymentRechargeCard: 0,
					TradePaymentPoints:       0,
					TradePaymentCredit:       0,
					TradePaymentRedpack:      0,
					TradeDiscount:            0,
					TradeAmount:              storeItemVo.MoneyAmount,
					TradeTitle:               orderInfo.OrderTitle,
					TradeCreateTime:          time.Now().UnixNano() / int64(time.Millisecond),
				}
				if in.Extra.OrderType == consts.OrderTypeSellerCreate {
					if decimal.NewFromFloat(storeItemVo.MoneyAmount).Equal(decimal.NewFromFloat(0)) {
						consumeTradeRow.OrderCommissionFee = 0
						consumeTradeRow.TradeAmount = consumeTradeRow.TradePaymentAmount
						consumeTradeRow.TradeDiscount = 0
						consumeTradeRow.TradeIsPaid = consts.ORDER_PAID_STATE_YES
						consumeTradeRow.TradePaidTime = gtime.Now().UnixMilli()
					}
				}
				if _, errConsumeTrade := service.ConsumeTrade().Add(ctx, consumeTradeRow); errConsumeTrade != nil {
					g.Log().Error(ctx, errConsumeTrade)
					return gerror.NewCode(code.OrderCreateFail, "订单支付信息失败")
				}

				orderData.OrderCommissionFee = commissionFee
				// 保存订单数据
				if _, errOrderData := dao.OrderData.Save(ctx, orderData); errOrderData != nil {
					g.Log().Error(ctx, errOrderData)
					return gerror.NewCode(code.OrderCreateFail, "保存订单数据失败")
				}
				// 供应商创建的0元订单，默认已支付
				if in.Extra.OrderType == consts.OrderTypeSellerCreate {
					if decimal.NewFromFloat(storeItemVo.MoneyAmount).Equal(decimal.NewFromFloat(0)) {
						if _, err := service.Order().SetPaidYes(ctx, orderId); err != nil {
							return err
						}
					}
				}
			}
		}

		return nil
	})

	orderAddOutput := &model.OrderAddOutput{
		OrderProductAmount:  in.Detail.OrderProductAmount,
		OrderItemAmount:     in.Detail.OrderItemAmount,
		OrderFreightAmount:  in.Detail.OrderFreightAmount,
		OrderDiscountAmount: in.Detail.OrderDiscountAmount,
		OrderMoneyAmount:    in.Detail.OrderMoneyAmount,
		OrderPointsAmount:   in.Detail.OrderPointsAmount,
		IsPaid:              in.Detail.IsPaid,
		OrderIds:            orderIdRow,
		OrderToActivityMp:   orderToActivityMp,
	}

	return orderAddOutput, errTx
}

// SellerUpdate 跟新订单，暂时只支持供应商修改订单
func (t *OrderCreateLogic) SellerUpdate(ctx context.Context, in *model.BuyerOrderAddInput) (*model.OrderAddOutput, error) {
	errTx := dao.OrderBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		skus, err := dao.OrderItem.Find(ctx, &do.OrderItemListInput{
			Where: do.OrderItem{
				OrderId: in.Extra.OrderId,
			},
		})
		if err != nil {
			return err
		}
		if len(skus) > 0 {
			// 删除order_item_info
			_, err = dao.OrderItemInfo.RemoveWhere(ctx, &do.OrderItemInfoListInput{
				Where: do.OrderItemInfo{
					OrderItemId: array.Column(skus, "OrderItemId"),
				},
			})
			if err != nil {
				return err
			}
			// 删除order_item
			_, err = dao.OrderItem.RemoveWhere(ctx, &do.OrderItemListInput{
				Where: do.OrderItem{
					OrderId: in.Extra.OrderId,
				},
			})
			if err != nil {
				return err
			}
		}
		// 删除付款信息
		_, err = dao.ConsumeTrade.RemoveWhere(ctx, nil, do.ConsumeTrade{OrderId: in.Extra.OrderId})
		if err != nil {
			return err
		}
		return nil
	})
	if errTx != nil {
		return nil, errTx
	}

	return t.Create(ctx, in)
}
func (t *OrderCreateLogic) PreCheckParams(ctx context.Context, in *model.BuyerOrderAddInput) error {
	if in.Freight < 0 {
		return gerror.NewCode(code.OrderCreateFail, "运费不能小于0")
	}

	if in.Extra.OrderType == consts.OrderTypeSellerCreate {
		deliveryTypeIdMp := map[model.DeliveryTypeEnum]struct{}{
			consts.DeliveryTypeExpress: {},
			consts.DeliveryTypeSelf:    {},
			consts.DeliveryTypeNo:      {},
		}
		if g.IsEmpty(in.DeliveryTypeId) {
			return gerror.NewCode(code.OrderCreateFail, "请选择配送方式")
		}
		if _, ok := deliveryTypeIdMp[in.DeliveryTypeId]; !ok {
			return gerror.NewCode(code.OrderCreateFail, "配送方式错误")
		}
		if in.WarehouseId > 0 {
			w, err := dao.WarehouseBase.Get(ctx, in.WarehouseId)
			if err != nil {
				return err
			}
			if w.StoreId != in.Extra.StoreId {
				return gerror.NewCode(code.OrderCreateFail, "仓库不属于该店铺")
			}
		}
		if in.Extra.BuyerStoreId == 0 {
			return gerror.NewCode(code.OrderCreateFail, "请选择客户")
		}
		n, err := dao.StoreCustomer.Count(ctx, &do.StoreCustomerListInput{
			Where: do.StoreCustomer{
				StoreId:      in.Extra.StoreId,
				BuyerStoreId: in.Extra.BuyerStoreId,
			},
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return gerror.NewCode(code.OrderCreateFail, "客户不属于该店铺")
		}
		if in.Extra.EmployeeId > 0 {
			n, err := dao.StoreEmployee.Count(ctx, &do.StoreEmployeeListInput{
				Where: do.StoreEmployee{
					StoreId: in.Extra.StoreId,
					UserId:  in.Extra.EmployeeId,
				},
			})
			if err != nil {
				return err
			}
			if n == 0 {
				return gerror.NewCode(code.OrderCreateFail, "操作员错误")
			}
		}
	}
	for _, v := range in.Items {
		if v.CartQuantity <= 0 {
			return gerror.NewCode(code.OrderCreateFail, "购买数量不能小于0")
		}
		if v.SellerSpecifyPrice < 0 {
			return gerror.NewCode(code.OrderCreateFail, "商品价格不能小于0")
		}
	}

	return nil
}
