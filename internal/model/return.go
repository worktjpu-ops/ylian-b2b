package model

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// 退货申请对象
type OrderReturnInput struct {
	ReturnId           string                    `json:"return_id,omitempty"`            // 退单号
	OrderId            string                    `json:"order_id,omitempty"`             // 订单编号
	ReturnItems        []*OrderReturnItemInputVo `json:"return_items,omitempty"`         // 订单商品表编号
	ReturnBuyerMessage string                    `json:"return_buyer_message,omitempty"` // 买家退货备注
	ReturnTel          string                    `json:"return_tel,omitempty"`           // 联系电话
	ReturnReasonId     uint                      `json:"return_reason_id,omitempty"`     // 退款理由编号
	StoreId            uint                      `json:"store_id,omitempty"`             // 店铺编号
	ReturnItemImage    string                    `json:"return_item_image,omitempty"`    // 退款凭据(DOT)
	UserId             uint                      `json:"user_id,omitempty"`              // 用户编号
	ReturnAllFlag      bool                      `json:"return_all_flag,omitempty"`      // 退货标记(BOOL):true-全退， false-单品退
	ReturnFlag         uint                      `json:"return_flag,omitempty"`          // 退货类型(ENUM): 0-不用退货;1-需要退货
	ReviewFlag         bool                      `json:"review_flag,omitempty"`          // 自动审核(BOOL): 0-不审核;1-自动审核
}

// 退货申请对象
type OrderReturnItemInputVo struct {
	OrderItemId        uint64  `json:"order_item_id,omitempty"`                                                                 // 订单商品表编号
	ReturnRefundAmount float64 `json:"return_refund_amount,omitempty"`                                                          // 退款金额
	ReturnItemNum      float64 `json:"return_item_num,omitempty" d:"1" v:"min:1|max:100000000#退款商品数量不能小于1|退款商品数量不能大于100000000"` // 退货商品数量
	//OrderItemCommissionFee float64 `json:"order_item_commission_fee,omitempty"`                                                     // 退货商品佣金
	ReturnReasonId     uint   `json:"return_reason_id,omitempty"`       // 退款理由编号
	ReturnBuyerMessage string `json:"return_buyer_message" dc:"买家售后备注"` // 买家备注
	ReturnItemImage    string `json:"return_item_image,omitempty"`      // 退款凭据(DOT)
}

// 退货申请对象Preview
type OrderReturnItemPreviewInputVo struct {
	OrderItemId        uint64  `json:"order_item_id,omitempty"`        // 订单商品表编号
	ReturnRefundAmount float64 `json:"return_refund_amount,omitempty"` // 退款金额
	//ReturnItemNum      uint    `json:"return_item_num,omitempty" d:"1" v:"min:1|max:100000000#退款商品数量不能小于1|退款商品数量不能大于100000000"` // 退货商品数量
	//OrderItemCommissionFee float64 `json:"order_item_commission_fee,omitempty"`                                                     // 退货商品佣金
	//ReturnReasonId  uint   `json:"return_reason_id,omitempty"`  // 退款理由编号
	//ReturnItemImage string `json:"return_item_image,omitempty"` // 退款凭据(DOT)
}

// OrderReturnRes 售后服务
type OrderReturnVo struct {
	entity.OrderReturn

	ReturnNum                float64              `json:"return_num" description:"退货商品总数量"`               // 退货商品总数量
	SubmitReturnRefundAmount float64              `json:"submit_return_refund_amount" description:"退款金额"` // 退款金额
	ReturnReasonName         string               `json:"return_reason_name" description:"售后理由"`          // 售后理由
	Items                    []*OrderReturnItemVo `json:"items" description:"退货订单商品信息"`                   // 退货订单商品信息

	BuyerUserName string `json:"buyer_user_name" dc:"客户名称"` // 客户名称
	DaName        string `json:"da_name" dc:"联系人"`          // 联系人
	DaMobile      string `json:"da_mobile" dc:"手机号码"`       // 手机号码
	DaProvince    string `json:"da_province" dc:"省份"`       // 省份
	DaCity        string `json:"da_city" dc:"市"`            // 市
	DaCounty      string `json:"da_county" dc:"县区"`         // 县区
	DaAddress     string `json:"da_address" dc:"详细地址"`      // 详细地址
}

// OrderReturnItemVo 退货订单商品
type OrderReturnItemVo struct {
	OrderId             string                      `json:"order_id" description:"订单编号"`                   // 订单编号
	OrderItemId         uint64                      `json:"order_item_id" description:"订单item_id"`         // 订单item_id
	ProductItemName     string                      `json:"product_item_name" description:"商品名称"`          // 商品名称
	UnitName            string                      `json:"unit_name" description:"单位"`                    // 单位
	ItemUnitPrice       float64                     `json:"item_unit_price" description:"单价"`              // 单价
	ReturnItemImageList []string                    `json:"return_item_image_list" description:"退款凭据"`     // 退款凭据
	ReturnItemNum       uint                        `json:"return_item_num" description:"退货商品数量"`          // 退货商品数量
	ReturnItemSubtotal  float64                     `json:"return_item_subtotal" description:"退款总额"`       // 退款总额
	OrderItemImage      string                      `json:"order_item_image" description:"商品图片"`           // 商品图片
	OrderItemSalePrice  float64                     `json:"order_item_sale_price" description:"商品实际成交价单价"` // 商品实际成交价单价
	OrderItemQuantity   uint                        `json:"order_item_quantity" description:"商品数量"`        // 商品数量
	ItemId              uint64                      `json:"item_id" description:"货品编号"`                    // 货品编号
	ItemName            string                      `json:"item_name" description:"商品名称"`                  // 商品名称
	ProductId           uint64                      `json:"product_id" description:"产品编号"`                 // 产品编号
	ProductName         string                      `json:"product_name" description:"商品名称"`               // 商品名称
	CanRefundAmount     float64                     `json:"can_refund_amount" description:"可退金额"`          // 可退金额
	CanRefundNum        float64                     `json:"can_refund_num" description:"可退数量"`             // 可退数量
	ReturnReasonList    []*entity.OrderReturnReason `json:"return_reason_list" description:"退货原因集合"`       // 退货原因集合
}

// BuyerOrderReturnItemVo 退货订单商品
type BuyerOrderReturnItemVo struct {
	OrderReturnItemId uint   `json:"order_return_item_id"`
	OrderId           string `json:"order_id" description:"订单编号"`           // 订单编号
	ReturnId          string `json:"return_id" description:"退单编号"`          // 退单编号
	OrderItemId       uint64 `json:"order_item_id" description:"订单item_id"` // 订单item_id
	ItemId            uint64 `json:"item_id" description:"货品编号"`            // 货品编号
	ProductId         uint64 `json:"product_id" description:"产品编号"`         // 产品编号
	StoreId           uint   `json:"store_id"`
	//BuyerUserId            uint        `json:"buyer_user_id"`
	BuyerStoreId           uint             `json:"buyer_store_id"`
	ReturnItemNum          int              `json:"return_item_num"`
	ReturnStateId          uint             `json:"return_state_id"`
	ReturnReasonId         uint             `json:"return_reason_id"   `
	ReturnReasonName       string           `json:"return_reason_name"   `
	ReturnItemNote         string           `json:"return_item_note"`
	ReturnItemStoreRemark  string           `json:"return_item_store_remark"`
	ReturnItemSubtotal     float64          `json:"return_item_subtotal" description:"退款总额"` // 退款总额
	ReturnItemCommisionFee float64          `json:"return_item_commision_fee"`
	ReturnItemImage        string           `json:"return_item_image"`
	OrderItem              entity.OrderItem `json:"order_item"`
	CreatedAt              *gtime.Time      `json:"created_at"`
	UpdatedAt              *time.Time       `json:"updated_at"`
}

type BuyerOrderReturnListOutput = ml.Pagination[*BuyerOrderReturnItemVo]

type BuyerOrderReturnListInput struct {
	OrderId string `json:"order_id"`
	PaginationInput
}

type OrderReturnOutput struct {
	Items   []*OrderReturnVo `json:"items"    dc:"分页数据内容"`
	Page    int              `json:"page"`    // 分页号码
	Total   int              `json:"total"`   // 总页数
	Records int              `json:"records"` // 数据总数
	Size    int              `json:"size"`    // 单页数量
}

// 新业务代码
// BuyerOrderReturnInput Buyer退款退货申请对象
type BuyerOrderReturnInput struct {
	ServiceTypeId      uint                      `json:"service_type_id"      dc:"售后服务类型(ENUM):1-退款;2-退货;3-换货;4-维修"` // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	OrderId            string                    `json:"order_id"             dc:"订单编号"`                             // 订单编号
	StoreId            uint                      `json:"-"`
	ReturnItems        []*OrderReturnItemInputVo `json:"return_items"         dc:"Items列表"`                       // 所选商品列表
	ReturnBuyerMessage string                    `json:"return_buyer_message" dc:"买家售后备注"`                        // 买家备注
	ReturnReasonId     uint                      `json:"return_reason_id"     dc:"售后理由编号"`                        // 售后理由编号
	ReturnAllFlag      bool                      `json:"return_all_flag"      dc:"售后标记(BOOL):true-全退， false-部分退"` // 售后标记(BOOL):true-全退， false-部分退
	ReturnRefundAmount float64                   `json:"return_refund_amount" dc:"退款金额"`                          // 退款金额
	//ReturnCommissionFee float64                   `json:"return_commission_fee"`

	//ReturnId           string                    `json:"return_id,omitempty"`            // 退单号
	//OrderId            string                    `json:"order_id,omitempty"`             // 订单编号
	//ReturnItems        []*OrderReturnItemInputVo `json:"return_items,omitempty"`         // 订单商品表编号
	//ReturnBuyerMessage string                    `json:"return_buyer_message,omitempty"` // 买家退货备注
	//ReturnTel          string                    `json:"return_tel,omitempty"`           // 联系电话
	//ReturnReasonId     uint                      `json:"return_reason_id,omitempty"`     // 退款理由编号
	//StoreId            uint                      `json:"store_id,omitempty"`             // 店铺编号
	//ReturnItemImage    string                    `json:"return_item_image,omitempty"`    // 退款凭据(DOT)
	//--UserId             uint                      `json:"user_id,omitempty"`              // 用户编号
	//ReturnAllFlag      bool                      `json:"return_all_flag,omitempty"`      // 退货标记(BOOL):true-全退， false-单品退
	//ReturnFlag         uint                      `json:"return_flag,omitempty"`          // 退货类型(ENUM): 0-不用退货;1-需要退货
	//ReviewFlag         bool                      `json:"review_flag,omitempty"`          // 自动审核(BOOL): 0-不审核;1-自动审核
}

// ---------------------------------------------------------------------------------------------------------------------
// seller: 售后维权列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerReturnListInput struct {
	ml.BaseList
	TimeRange

	Search         string   `json:"search"  `
	SearchOrder    string   `json:"search_order"`  // 搜索
	SearchReturn   string   `json:"search_return"` // 搜索
	StoreId        uint     `json:"store_id"`      // 店铺编号
	ReturnId       []string `json:"return_id"`     // 退单号
	OrderId        []string `json:"order_id"`      // 买家编号
	ReturnStateId  []uint   `json:"return_state_id"`
	ReturnReasonId []uint   `json:"return_reason_id"` // 退款理由
	BuyerStoreId   []uint   `json:"buyer_store_id"`   // 店铺编号
}
type SellerReturnVo struct {
	entity.OrderReturnItem
	ProductVo *ProductItemVo `json:"product_vo"`
}
type SellerReturnListOutput ml.Pagination[*SellerReturnVo]

// ---------------------------------------------------------------------------------------------------------------------
// seller: 售后维权详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerReturnDetail struct {
	entity.OrderReturn
	Item        *entity.OrderReturnItem `json:"item"`
	OrderItemVo *SellerOrderItemVo      `json:"order_item_vo"`
	SellerStore *StoreBaseVo            `json:"seller_store"`
	BuyerStore  *StoreBaseVo            `json:"buyer_store"`
	ProductVo   *ProductItemVo          `json:"product_vo"`
	SkuSpec     []*ISpecVo              `json:"sku_spec"`
}

// ---------------------------------------------------------------------------------------------------------------------
// seller: 协商列
// ---------------------------------------------------------------------------------------------------------------------

type SellerReturnAuditInput struct {
	StoreId       uint            `json:"store_id"`
	ReturnId      string          `json:"return_id"`
	ReturnStateId ReturnStateEnum `json:"return_state_id"`
	Remark        string          `json:"remark"`
}

// ---------------------------------------------------------------------------------------------------------------------
// seller: 协商列
// ---------------------------------------------------------------------------------------------------------------------

type SellerReturnAuditLog struct {
	entity.OrderReturn
}
