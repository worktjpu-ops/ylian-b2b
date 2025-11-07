package consts

import "yinglianai.com/internal/model"

// ProductInventoryLock		product_inventory_lock 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
const (
	PT_INVENTORY_ORDER_LOCK uint = 1001 //  下单锁定
	PT_INVENTORY_PAY_LOCK   uint = 1002 //  支付锁定
)

// ProductStateId   product_state_id 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
const (
	ProductStateIllegal     model.ProductStateEnum = 1000 // 违规下架禁售
	ProductStateNormal      model.ProductStateEnum = 1001 // 正常
	ProductStateOffTheShelf model.ProductStateEnum = 1002 // 下架
	ProductStateDelete      model.ProductStateEnum = 1010 // 软删除
)

// ProductVerifyId  product_verify_id 商品审核(ENUM):3001-审核通过;3002-审核中;3000-审核未通过
const (
	PRODUCT_VERIFY_REFUSED uint = 3000 // 审核未通过
	PRODUCT_VERIFY_PASSED  uint = 3001 // 审核通过
	PRODUCT_VERIFY_WAITING uint = 3002 // 审核中

)
const (
	// 商品种类
	PRODUCT_KIND_ENTITY uint = 1201 // 实体商品	实物商品 （网购物流发货）
	PRODUCT_KIND_FUWU   uint = 1202 // 预购订单	服务类   （无需物流-门店或者上门服务，核销）
	PRODUCT_KIND_CARD   uint = 1203 // 电子卡券	电子卡券 （无需物流，发送代码即代表订单完成-目前同步处理，未来可以异步处理）
	PRODUCT_KIND_WAIMAI uint = 1204 // 外卖订单	外卖订单 （同城配送），类似PRODUCT_KIND_ENTITY， 根据类型增加配送时间选项。可以由O2O店铺类型决定是否需要配送时间等等
	PRODUCT_KIND_EDU    uint = 1205 // 教育课程类订单

)

// ProductTransportId   配送服务(ENUM):1001-快递发货;1002-到店自提;1003-上门服务
const (
	PtDeliveryExpress = "1001" // 快递发货
	PtDeliveryPickup  = "1002" // 到店自提
	PtDeliveryService = "1003" // 上门服务
)

// DeliveryTypeId           配送方式
const (
	DeliveryTypeEms        model.DeliveryTypeEnum = 2  //EMS（邮政）
	DeliveryTypeMail       model.DeliveryTypeEnum = 3  //平邮
	DeliveryTypeAirFreight model.DeliveryTypeEnum = 4  //货运（空运、水运、铁路运输、公路运输）
	DeliveryTypeSelfPickUp model.DeliveryTypeEnum = 5  //自提（运费 0 元）
	DeliveryTypeExpress    model.DeliveryTypeEnum = 10 //快递配送
	DeliveryTypeSelf       model.DeliveryTypeEnum = 11 //自有物流
	DeliveryTypeNo         model.DeliveryTypeEnum = 20 //无需物流

	DeliveryTimeNoLimit    model.DeliveryTypeEnum = 31 //不限送货时间：周一至周日
	DeliveryTimeWorkingDay model.DeliveryTypeEnum = 32 //工作日送货：周一至周五
	DeliveryTimeWeekend    model.DeliveryTypeEnum = 33 //双休日、假日送货：周六至周日
)

// 商品来源(ENUM):1000-发布;1001-天猫;1002-淘宝;1003-阿里巴巴;1004-京东;
const (
	PRODUCT_SOURCE_PUBLISH uint = 1000 // 发布
	PRODUCT_SOURCE_TMALL   uint = 1001 // 天猫
	PRODUCT_SOURCE_TB      uint = 1002 // 淘宝
	PRODUCT_SOURCE_ALIBABA uint = 1003 // 阿里巴巴
	PRODUCT_SOURCE_JD      uint = 1004 // 京东
)

// VerifyInventoryId   校验库存 10 跟随系统设置; 20 校验库存; 30 不校验库存
const (
	FollowSystem     model.VerifyInventoryEnum = 10 // 跟随系统设置
	CheckInventory   model.VerifyInventoryEnum = 20 // 校验库存
	NoCheckInventory model.VerifyInventoryEnum = 30 // 不校验库存
)

// FreightType         运费类型 (ENUM):100-包邮;200-到付
const (
	FreightTypeFree           model.FreightTypeEnum = 100 // 包邮
	FreightTypeCashOnDelivery model.FreightTypeEnum = 200 // 到付
)
