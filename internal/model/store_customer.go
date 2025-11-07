package model

import (
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：绑定客户
// ---------------------------------------------------------------------------------------------------------------------

type BatchBindBuyerInput struct {
	StoreId       uint             `json:"store_id"                  ` // 供应商店铺编号
	BuyerStoreIds []uint           `json:"buyer_store_ids"           ` // 采购商店铺编号
	VisibleScope  VisibleScopeEnum `json:"visible_scope"`

	SellerId uint `json:"seller_id"`
	BuyerId  uint `json:"buyer_id"` // 用户编号

	Scene     string
	ShareCode string // 分享码
}

type DomesticAddress struct {
	ProvinceId int64  `json:"province_id"        ` // 省份ID
	Province   string `json:"province"           ` // 省份
	CityId     int64  `json:"city_id"            ` // 市ID
	City       string `json:"city"               ` // 市
	CountyId   int64  `json:"county_id"          ` // 县区ID
	County     string `json:"county"             ` // 县区
	Address    string `json:"address"        `     // 详细地址
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：添加客户
// ---------------------------------------------------------------------------------------------------------------------

type CustomerAddInput struct {
	SellerCustomerAddBase
	IsCert bool               `json:"is_cert"`
	Cert   SellerCustomerCert `json:"cert"`

	StoreId               uint            `json:"store_id"                   ` // 店铺编号
	SellerId              uint            `json:"seller_id"                  `
	StoreAddress          DomesticAddress `json:"store_address"        `           // 门店地址，同时也是默认收货地址
	SecondDeliveryAddress DomesticAddress `json:"second_delivery_address"        ` // 其它收货地址

	CreditAmount    float64 `json:"credit_amount"  `          // 赊账额度
	OrderAutoAudit  bool    `json:"order_auto_audit"  `       // 订单自动审核的开关，true和false
	SettlementType  string  `json:"settlement_type"  `        // 结算方式{PayFirst|PayAfterDelivery|MonthPay|RegularPay|RollingPay|NonFixedTermPay}
	TagIds          []int64 `json:"tag_ids"                 ` // 标签
	SetVisibleScope *AddCustomerVisibleScopeInput
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：编辑客户
// ---------------------------------------------------------------------------------------------------------------------

type CustomerEditInput struct {
	SellerCustomerAddBase
	IsCert bool               `json:"is_cert"`
	Cert   SellerCustomerCert `json:"cert"`

	StoreId      uint `json:"store_id"                  ` // 店铺编号
	SellerId     uint `json:"seller_id"                  `
	BuyerStoreId uint `json:"buyer_store_id"                  ` // 采购商ID

	StoreAddress          DomesticAddress `json:"store_address"        `           // 门店地址，同时也是默认收货地址
	SecondDeliveryAddress DomesticAddress `json:"second_delivery_address"        ` // 其它收货地址

	CreditAmount   float64 `json:"credit_amount"  `          // 赊账额度
	OrderAutoAudit bool    `json:"order_auto_audit"  `       // 订单自动审核的开关，true和false
	SettlementType string  `json:"settlement_type"  `        // 结算方式{PayFirst|PayAfterDelivery|MonthPay|RegularPay|RollingPay|NonFixedTermPay}
	TagIds         []int64 `json:"tag_ids"                 ` // 标签
}

type CustomerSettlementInput struct {
	StoreId        uint    `json:"store_id"                  `       // 店铺编号
	BuyerStoreId   uint    `json:"buyer_store_id"                  ` // 采购商ID
	CreditAmount   float64 `json:"credit_amount"  `                  // 赊账额度
	OrderAutoAudit bool    `json:"order_auto_audit"  `               // 订单自动审核的开关，true和false
	SettlementType string  `json:"settlement_type"  `                // 结算方式{PayFirst|PayAfterDelivery|MonthPay|RegularPay|RollingPay|NonFixedTermPay}
}

type CustomerCertEditInput struct {
	StoreId      uint `json:"store_id"                  `       // 店铺编号
	BuyerStoreId uint `json:"buyer_store_id"                  ` // 店铺编号
	SellerCustomerCert
}

type SellerCustomerAddBase struct {
	Phone       string `p:"phone"    v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `p:"country_code" d:"+86" v:"required#请输入国家码"`

	StoreType StoreTypeEnum `json:"store_type"               v:"required|in:1,11#请输入店铺类型"`      // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreName string        `json:"store_name"               v:"required|y_store_name#请输入店铺名称"` // 店铺名称

	CompanyContacter string `json:"company_contacter"        ` // 联系人
	OtherContacter   string `json:"other_contacter"          ` // 其他联系人
	StoreNumber      string `json:"store_number"             ` // 客户编码
}

type SellerCustomerCert struct {
	LegalLicenceFrontUrl string `json:"legal_licence_front_url"  v:"required|url|max-length:256"`
	LegalLicenceBackUrl  string `json:"legal_licence_back_url"    v:"required|url|max-length:256"`

	CompanyLegalPerson     string `json:"company_legal_person"     v:"required#请输入法人姓名"` // 公司法人
	CompanyIdcard          string `json:"company_idcard"           v:"required#请输入身份证"`  // 公司法人省份证
	CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   v:"url"`              // 门头照
	CompanyBusinessLicense string `json:"company_business_license" v:"url"`              // 营业执照
}

type CustomerTxtAddInput struct {
	Content   string `json:"content"`
	IsOnlyErr bool   `json:"is_only_err"`

	StoreId  uint `json:"store_id"                  ` // 店铺编号
	SellerId uint `json:"seller_id"                  `
}

type CustomerTxtAddVo struct {
	StoreName        string `json:"store_name"               v:"required|y_customer_name#请输入客户名称"` // 店铺名称
	StoreTypeName    string `json:"store_type_name"          v:"required|in:门店,集团#请输入客户属性"`        // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	Phone            string `json:"phone"                    v:"required|phone#请输入联系电话|联系电话式错误"`
	CompanyContacter string `json:"company_contacter"        ` // 联系人

	StoreType StoreTypeEnum `json:"store_type"` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	Row       string        `json:"row"`
	Index     int           `json:"index"`
	Err       []string      `json:"err"`
}

type CustomerTxtAddOutput struct {
	Data       []*CustomerTxtAddVo `json:"data"`
	SuccessNum int                 `json:"success_num"`
	FailNum    int                 `json:"fail_num"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：客户认证
// ---------------------------------------------------------------------------------------------------------------------

type CustomerCertInfo struct {
	entity.StoreInfo
	ExpInfo            *AuditBuyerStore `json:"exp_info"`
	LastAuditStoreType StoreTypeEnum
}

type CustomerCertRecordListInput struct {
	ml.BaseList
	TimeRange

	Search       string `json:"search"  `
	StoreId      uint   `json:"store_id"                  `       // 店铺编号
	BuyerStoreId uint   `json:"buyer_store_id"                  ` // 店铺编号
}

type CustomerCertRecordVo struct {
	entity.OptLog
	OptMsgVo       []*OptMsg      `json:"opt_msg_vo"`
	AuditOptMsgVo  []*OptMsg      `json:"audit_opt_msg_vo"`
	AuditOptLog    *entity.OptLog `json:"audit_opt_log"  ` // 店铺信息
	OptStore       *StoreBaseVo   `json:"opt_store"  `     // 店铺信息
	OptUserAccount string         `json:"opt_user_account"`
}

type CustomerCertRecordListOutput struct {
	Items   []*CustomerCertRecordVo // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：客户列表
// ---------------------------------------------------------------------------------------------------------------------

type SearchCustomerListInput struct {
	ml.BaseList
	TimeRange

	Search           string          `json:"search"  `
	StoreId          uint            `json:"store_id"`                         // 店铺编号
	BuyerStoreId     uint            `json:"buyer_store_id"`                   // 门店编号
	BuyerStoreCert   []StoreCertEnum `json:"buyer_store_cert"`                 // 认证
	SalesmanIds      []uint          `json:"salesman_ids"                    ` // 业务员
	StoreType        uint            `json:"store_type"                      ` // 客户类别：门店/集团
	TagIds           []int64         `json:"tag_ids"                         ` // 客户标签
	CustomerFromType string          `json:"customer_from_type"  `             // 客户来源

	IsShowVisibleScope bool `json:"is_show_visible_scope"  ` // 是否显示可见范围
}

type SearchCustomerVo struct {
	entity.StoreCustomer
	BuyerStore     *StoreBaseVo       `json:"buyer_store"  `      // 店铺信息
	BuyerStoreInfo *StoreInfoVo       `json:"buyer_store_info"  ` // 店铺信息
	ScopeTag       []*entity.StoreTag `json:"scope_tag"  `        // 范围标签
	RegisterSource string             `json:"register_source"  `  // 客户来源（注册角度）
	SalesmanName   string             `json:"salesman_name"  `    // 业务员名字

	VisibleScopeList  []*CustomerVisibleScopeVo `json:"visible_scope_list"  ` // 可见范围
	BelongToEmployees []*BelongToEmployee       `json:"belong_to_employee"  ` // 所属员工
}
type BelongToEmployee struct {
	BuyerStoreId uint `json:"buyer_store_id"` // 用户店铺编号
	entity.UserInfo
}
type SellerCustomerDetail struct {
	entity.StoreCustomer
	BuyerStore     *StoreBaseVo       `json:"buyer_store"  `      // 店铺信息
	BuyerStoreInfo *StoreInfoVo       `json:"buyer_store_info"  ` // 店铺信息
	ScopeTag       []*entity.StoreTag `json:"scope_tag"  `        // 范围标签
	CreditAmount   float64            `json:"credit_amount"  `    // 赊账额度
	SettlementType string             `json:"settlement_type"  `  // 结算方式
	OrderAutoAudit bool               `json:"order_auto_audit"  ` // 订单自动审核的开关
	RegisterSource string             `json:"register_source"  `  // 客户来源（注册角度）
	SalesmanName   string             `json:"salesman_name"  `    // 业务员名字

	SecondDeliveryAddress DomesticAddress `json:"second_delivery_address"        ` // 其它收货地址

	VisibleScopeList []*CustomerVisibleScopeVo `json:"visible_scope_list"  ` // 可见范围
}

type SearchCustomerListOutput struct {
	Items   []*SearchCustomerVo // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type SimpleCustomerInput struct {
	Search  string `json:"search"  `
	StoreId uint   `json:"-"                  ` // 店铺编号
}
type SimpleCustomer struct {
	StoreId          uint   `json:"store_id"                  ` // 店铺编号
	StoreName        string `json:"store_name"                ` // 店铺名称
	StoreLogo        string `json:"store_logo"                ` // 店铺logo
	StoreType        uint   `json:"store_type"                ` // 店铺类型
	CompanyPhone     string `json:"company_phone"            `  // 店铺电话
	CompanyIntl      string `json:"company_intl"             `  // 电话国家码
	CompanyContacter string `json:"company_contacter"        `  // 联系人
}

// 采购商的合作用户
type BuyerCustomerVo struct {
	entity.StoreCustomer
	SellerStore     *StoreBaseVo `json:"seller_store"  `      // 店铺信息
	SellerStoreInfo *StoreInfoVo `json:"seller_store_info"  ` // 店铺信息
}

type BuyerCustomerListInput struct {
	ml.BaseList
	TimeRange

	Search         string          `json:"search"  `
	SellerStoreId  uint            `json:"seller_store_id"`  // 店铺编号
	BuyerStoreId   uint            `json:"buyer_store_id"`   // 店铺编号
	BuyerStoreCert []StoreCertEnum `json:"buyer_store_cert"` // 店铺编号
}

type BuyerCustomerListOutput struct {
	Items   []*BuyerCustomerVo // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 协议价：h5列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerProtocolPriceListInput struct {
	ml.BaseList
	TimeRange

	StoreId      uint   `json:"store_id"`
	BuyerStoreId uint   `json:"buyer_store_id"      `
	Search       string `json:"search"` // 搜索
	ProductId    uint64 `json:"product_id"        `
}

type SellerSkuProtocolPriceVo struct {
	entity.StoreProtocolPrice
	ProductItem *ProductItemVo     `json:"product_item"            ` // 副标题(DOT):SKU名称
	SkuSpec     []*ISpecVo         `json:"sku_spec"`
	ItemUnit    *ProductItemUnitVo `json:"item_unit"`
}
type SellerH5ProtocolPriceVo struct {
	SellerProductIndexVo
	BuyerStoreId uint         `json:"buyer_store_id" orm:"buyer_store_id" ` // 采购商编号
	BuyerStore   *StoreBaseVo `json:"buyer_store"  `                        // 店铺信息
	SellerStore  *StoreBaseVo `json:"seller_store"  `                       // 店铺信息

	Skus []*SellerSkuProtocolPriceVo `json:"skus"`
}

type SellerH5ProtocolPriceListOutput ml.Pagination[*SellerH5ProtocolPriceVo]

// ---------------------------------------------------------------------------------------------------------------------
// 协议价：pc列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPcProtocolPriceVo struct {
	entity.StoreProtocolPrice
	BuyerStore  *StoreBaseVo       `json:"buyer_store"  `            // 店铺信息
	SellerStore *StoreBaseVo       `json:"seller_store"  `           // 店铺信息
	ProductItem *ProductItemVo     `json:"product_item"            ` // 副标题(DOT):SKU名称
	SkuSpec     []*ISpecVo         `json:"sku_spec"`
	ItemUnit    *ProductItemUnitVo `json:"item_unit"`
}

type SellerPcProtocolPriceListOutput ml.Pagination[*SellerPcProtocolPriceVo]

// ---------------------------------------------------------------------------------------------------------------------
// 协议价：修改、添加
// ---------------------------------------------------------------------------------------------------------------------

type ProtocolPriceKey struct {
	StoreId      uint   `json:"store_id"`
	BuyerStoreId uint   `json:"buyer_store_id"` // 店铺编号
	ItemId       uint64 `json:"item_id"`        // 商品编号
	UnitId       uint64 `json:"unit_id"`
}

type ProtocolPriceSave struct {
	ProtocolPriceKey

	ProductId     uint64  `json:"product_id"`     // 商品编号
	ProtocolPrice float64 `json:"protocol_price"` // 购买商品数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 会员价：列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerMemberPriceListInput struct {
	ml.BaseList
	TimeRange

	StoreId   uint   `json:"store_id"`
	ProductId uint64 `json:"product_id"`
	ItemId    uint   `json:"item_id"`
	TagId     uint   `json:"tag_id"`
	Search    string `json:"search"` // 搜索
}

type SellerMemberPriceVo struct {
	entity.StoreTag
	ProductId     int64              `json:"product_id"              ` // 商品SKU编号
	ItemId        int64              `json:"item_id"              `    // 商品SKU编号
	ItemName      string             `json:"item_name"            `    // 副标题(DOT):SKU名称
	ItemImage     string             `json:"item_image"           `    // 商品主图
	ItemCostPrice float64            `json:"item_cost_price"      `    // 成本价
	ItemUnitPrice float64            `json:"item_unit_price"      `    // 零售价
	MemberPrice   float64            `json:"member_price"         `    // 会员价
	SkuSpec       []*ISpecVo         `json:"sku_spec"`
	UnitId        int64              `json:"unit_id"             `
	ItemUnit      *ProductItemUnitVo `json:"item_unit"`
}

type SellerMemberPriceListOutput ml.Pagination[*SellerMemberPriceVo]

// ---------------------------------------------------------------------------------------------------------------------
// 会员价：修改、添加
// ---------------------------------------------------------------------------------------------------------------------

type MemberPriceKey struct {
	StoreId uint   `json:"store_id"`
	TagId   int64  `json:"tag_id"`  // 店铺编号
	ItemId  uint64 `json:"item_id"` // 商品编号
	UnitId  int64  `json:"unit_id"` // 店铺编号
}

type MemberPriceSave struct {
	MemberPriceKey

	ProductId   uint64  `json:"product_id"`
	MemberPrice float64 `json:"member_price"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 标签列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagListInput struct {
	ml.BaseList
	TimeRange

	StoreId  uint         `json:"store_id"`
	TagState TagStateEnum `json:"tag_state"` // 标签状态： 10启用中 20已禁用
	Search   string       `json:"search"`
}
type SellerTagDetail struct {
	entity.StoreTag
	BuyerStore []*StoreBaseVo `json:"buyer_store"  ` // 店铺信息
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 绑定客户
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagAdd struct {
	StoreId  uint   `json:"store_id"`
	SellerId uint64 `json:"seller_id"`

	TagName       string `json:"tag_name"`
	BuyerStoreIdS []uint `json:"buyer_store_ids"`
}
type SellerTagEdit struct {
	TagId int64 `json:"tag_id"`
	SellerTagAdd
}

type SellerTagBind struct {
	TagId        int64 `json:"tag_id"                  `
	StoreId      uint  `json:"store_id"`
	BuyerStoreId uint  `json:"buyer_store_id"          `
}

// SellerTagCustomerListInput 获取绑定客户列表
type SellerTagCustomerListInput struct {
	ml.BaseList
	TimeRange

	StoreId uint   `json:"store_id"`
	Search  string `json:"search"`
	TagId   int64  `json:"tag_id"`
}

type SellerTagCustomerListOutput struct {
	Items   []*StoreBaseVo // 列表
	Page    int            // 分页号码
	Total   int            // 总页数
	Records int            // 数据总数
	Size    int            // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：设置可见范围
// ---------------------------------------------------------------------------------------------------------------------

type AddCustomerVisibleScopeInput struct {
	BuyerStoreIds []uint           `json:"buyer_store_ids"`
	VisibleScope  VisibleScopeEnum `json:"visible_scope"   v:"required|in:ALL,SELF,GROUP" d:"ALL"`
	ScopeVal      []int64          `json:"scope_val"`

	StoreId uint `json:"-"`
}

type CustomerVisibleScopeVo struct {
	entity.StoreCustomerScope
	SellerStore *StoreBaseVo `json:"seller_store"`
}
