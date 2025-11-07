package consts

import "yinglianai.com/internal/model"

const (
	MAX_LIST_NUM = 999999

	CodeBusinessValidationFailed = 300
)

// 商品排序规则
const (
	ProductOrderBySaleNum       = "sale"          // 销量排序
	ProductOrderByPrice         = "price"         // 价格排序
	ProductOrderByEvaluate      = "evaluate"      // 评价排序
	ProductOrderByComprehensive = "comprehensive" // 综合排序
)

// 商品排序规则
const (
	ProductTagAtBestSeller       = "BestSeller"       // 热卖
	ProductTagAtPeerHotSelection = "PeerHotSelection" // 同行热选
	ProductTagAtLatestPremiumPt  = "LatestPremiumPt"  // 优品上新
)

// 商品筛选状态
const (
	SellerProductTagAtDiscount = "Discount" // 有折扣
	SellerProductTagAtOffShelf = "OffShelf" // 已下架
	SellerProductTagAtInSale   = "InSale"   // 已上架
	SellerProductTagAtSoldOut  = "SoldOut"  // 已售完
)

// 店铺类型(ENUM): 1-采购商; 2-供应商店铺
const (
	StoreTypePurchaser = 1
	StoreTypeSupplier  = 2
)

// 店铺状态(BOOL):0-关闭;1-运营中
const (
	StoreStatusClose = 0
	StoreStatusOpen  = 1
)

const (
	TOP3  = 3
	TOP5  = 5
	TOP10 = 10
)

// seq_type 平台标识类型: 1 订单；2 退货；3 库存；4 出库；6 充值；
const (
	SeqTypeOrder  model.SeqTypeEnum = 1 // 订单
	SeqTypeReturn model.SeqTypeEnum = 2 // 退货
	SeqTypeStock  model.SeqTypeEnum = 3 // 库存
	SeqTypeOut    model.SeqTypeEnum = 4 // 出库

	SeqTypeRecharge     model.SeqTypeEnum = 6 // 充值
	SeqTypeCombineOrder model.SeqTypeEnum = 7 // 联合订单
	SeqTypeDivideOrder  model.SeqTypeEnum = 8 // 分账订单
	SeqTypeDRepayment   model.SeqTypeEnum = 9 // 还款订单

	SeqTypeSkuNo           model.SeqTypeEnum = 10 // SKU商家编码
	SeqTypeRefund          model.SeqTypeEnum = 11 // 退款申请号
	SeqTypeWithdraw        model.SeqTypeEnum = 12 // 提现申请号
	SeqTypeLogistic        model.SeqTypeEnum = 13 // 发货单号
	SeqStockPurchase       model.SeqTypeEnum = 14 // 采购单号
	SeqPickReturn          model.SeqTypeEnum = 15 // 退单单号
	SeqStockPurchaseReturn model.SeqTypeEnum = 16 // 采购退单单号
	SeqStockTransfer       model.SeqTypeEnum = 17 // 调拨转仓单号
	SeqFeeApply            model.SeqTypeEnum = 18 // 付费订阅
	SeqStockTaking         model.SeqTypeEnum = 19 // 库存盘点单号
)

// 商品销售价格类型来源 SalePriceFromType (ENUM): 10:商品销售价（零售价 - 活动价);  20: 协议价;  30：零售价; 40：成本价; 50：市场价;
const (
	SalePriceFromTypeDefault  = 10 // 商品销售价（零售价 - 活动价)
	SalePriceFromTypeProtocol = 20 // 协议价
	SalePriceFromTypeUnit     = 30 // 零售价
	SalePriceFromTypeCost     = 40 // 成本价
	SalePriceFromTypeMarket   = 50 // 市场价
	SalePriceFromTypeMember   = 60 // 客群价(等价之前的会员价)
)
