package entity

import "github.com/gogf/gf/v2/os/gtime"

// OrderItem is the golang structure for table order_item.
type OrderItem struct {
	OrderItemId                  uint64      `json:"order_item_id"                    `      // 编号
	OrderId                      string      `json:"order_id"                         `      // 订单编号
	BuyerId                      uint        `json:"buyer_id"                         `      // 买家编号
	BuyerStoreId                 uint        `json:"buyer_store_id"                   `      // 买家店铺编号
	StoreId                      uint        `json:"store_id"                         `      // 卖家店铺编号
	ProductId                    uint64      `json:"product_id"                       `      // 产品编号
	ProductName                  string      `json:"product_name"                     `      // 商品名称
	ItemId                       uint64      `json:"item_id"                          `      // 货品编号
	ItemName                     string      `json:"item_name"                        `      // 商品名称
	CategoryId                   uint        `json:"category_id"                      `      // 分类编号
	ItemCostPrice                float64     `json:"item_cost_price"                  `      // 成本价
	ItemUnitPrice                float64     `json:"item_unit_price"                  `      // 商品价格单价
	ItemUnitPoints               float64     `json:"item_unit_points"                 `      // 资源1单价
	ItemUnitSp                   float64     `json:"item_unit_sp"                     `      // 资源2单价
	OrderItemSalePrice           float64     `json:"order_item_sale_price"            `      // 商品实际成交价单价
	OrderItemQuantity            float64     `json:"order_item_quantity"              `      // 商品数量
	OrderItemInventoryLock       uint        `json:"order_item_inventory_lock"        `      // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	OrderItemImage               string      `json:"order_item_image"                 `      // 商品图片
	OrderItemReturnNum           float64     `json:"order_item_return_num"            `      // 退货数量
	OrderItemReturnSubtotal      float64     `json:"order_item_return_subtotal"       `      // 退款总额
	OrderItemReturnAgreeAmount   float64     `json:"order_item_return_agree_amount"   `      // 退款金额:同意额度
	OrderItemAmount              float64     `json:"order_item_amount"                `      // 商品实际总金额: order_item_sale_price * order_item_quantity
	OrderItemDiscountAmount      float64     `json:"order_item_discount_amount"       `      // 优惠金额:只考虑单品的，订单及店铺总活动优惠不影响
	OrderItemAdjustFee           float64     `json:"order_item_adjust_fee"            `      // 手工调整金额
	OrderItemPointsFee           float64     `json:"order_item_points_fee"            `      // 积分费用
	OrderItemPointsAdd           float64     `json:"order_item_points_add"            `      // 赠送积分
	OrderItemPaymentAmount       float64     `json:"order_item_payment_amount"        `      // 实付金额: order_item_payment_amount =  order_item_amount - order_item_discount_amount - order_item_adjust_fee - order_item_point_fee
	OrderItemCanRefundAmount     float64     `json:"order_item_can_refund_amount" gorm:"-" ` // 最终在线支付金额(退款金额):order_item_payment_amount - order_item_voucher - order_item_reduce
	OrderItemEvaluationStatus    uint        `json:"order_item_evaluation_status"     `      // 评价状态(ENUM): 0-未评价;1-已评价;2-失效评价
	OrderItemCommissionRate      float64     `json:"order_item_commission_rate"       `      // 分佣金比例百分比
	OrderItemCommissionFee       float64     `json:"order_item_commission_fee"        `      // 佣金
	OrderItemCommissionFeeRefund float64     `json:"order_item_commission_fee_refund" `      // 退款佣金
	PolicyDiscountrate           float64     `json:"policy_discountrate"              `      // 价格策略折扣率
	OrderItemVoucher             float64     `json:"order_item_voucher"               `      // 分配优惠券额度
	OrderItemReduce              float64     `json:"order_item_reduce"                `      // 分配满减额度
	OrderItemNote                string      `json:"order_item_note"                  `      // 备注
	OrderItemFile                string      `json:"order_item_file"                  `      // 订单附件
	OrderItemConfirmFile         string      `json:"order_item_confirm_file"          `      // 商家附件
	OrderItemConfirmStatus       bool        `json:"order_item_confirm_status"        `      // 买家确认状态(BOOL):0-为确认;1-已确认
	OrderItemSalerId             uint        `json:"order_item_saler_id"              `      // 单品分销者编号
	ItemSrcId                    int64       `json:"item_src_id"                      `      // 分销商品编号
	OrderItemSupplierSync        bool        `json:"order_item_supplier_sync"         `      // 拆单同步状态(BOOL):0-未同步;1-已同步
	SrcOrderId                   string      `json:"src_order_id"                     `      // 来源订单
	OrderItemReturnAgreeNum      float64     `json:"order_item_return_agree_num"      `      // 同意退货数量
	UnitId                       int64       `json:"unit_id"                    `            // 单位编码
	Version                      uint        `json:"version"                          `      // 版本
	CreatedAt                    *gtime.Time `json:"created_at"    orm:"created_at"    `     // 创建时间
	UpdatedAt                    *gtime.Time `json:"updated_at"    orm:"updated_at"    `     // 跟新时间
	ReturnStateId                uint        `json:"return_state_id"                    `    // 售后状态，未申请售后-10(默认); 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;

	ItemSavePrice   float64  `json:"item_save_price" gorm:"-"`   // 节省单价
	IfReturn        bool     `json:"if_return" gorm:"-"`         // 是否可退货
	ReturnIds       []string `json:"return_ids" gorm:"-"`        // 服务编号
	ProductItemName string   `json:"product_item_name" gorm:"-"` // Spec名称
}

type OrderItemPlus struct {
	OrderItem
	Unit     *ProductItemUnit `json:"unit"                  `   // 单位（精确到ItemUnit）
	SkuSpec  string           `json:"sku_spec"                ` // 整个Sku的规格
	ItemUnit string           `json:"item_unit"              `  // 整个Sku的单位
}
