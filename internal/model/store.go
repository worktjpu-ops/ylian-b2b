package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type StoreBaseListInput struct {
	ml.BaseList
	Where do.StoreBase // 查询条件
}

type StoreBaseListOutput struct {
	Items   []*entity.StoreBase // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑店铺
// ---------------------------------------------------------------------------------------------------------------------

type StoreEditInput struct {
	StoreId   uint   `json:"store_id"`
	StoreName string `json:"store_name"               ` // 店铺名称
	StoreLogo string `json:"store_logo"               ` // 店铺logo
	//StoreType       StoreTypeEnum `json:"store_type"               ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreProvinceId int64  `json:"store_province_id"        ` // 省份
	StoreProvince   string `json:"store_province"           ` // 省份
	StoreCityId     int64  `json:"store_city_id"            ` // 市
	StoreCity       string `json:"store_city"               ` // 市
	StoreCountyId   int64  `json:"store_county_id"          ` // 县区
	StoreCounty     string `json:"store_county"             ` // 县区
	StoreAddress    string `json:"store_address"            ` // 店铺详细地址

	CompanyPhone     string `json:"company_phone"    ` // 店铺电话
	CompanyIntl      string `json:"company_intl"     ` // 电话国家码
	CompanyContacter string `json:"company_contacter"` // 联系人
	OtherContacter   string `json:"other_contacter"  ` // 其他联系人
	WxChat           string `json:"wx_chat"`           // 微信
	Follower         string `json:"follower"`          // 跟进人

	CompanyLegalPerson string `json:"company_legal_person"     ` // 公司法人
	CompanyIdcard      string `json:"company_idcard"           ` // 公司法人省份证

	CompanyBusinessLicense string `json:"company_business_license" ` // 营业执照
	CompanyDoorheadPhoto   string `json:"company_doorhead_photo"   ` // 门头照

	CompanyNature string `json:"company_nature"` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"`   // 供应商公司类型: 10 企业商户;20 小微商户

	StoreNumber string `json:"store_number"             ` // 客户编码
}

// ---------------------------------------------------------------------------------------------------------------------
// 认证店铺
// ---------------------------------------------------------------------------------------------------------------------

type BuyerStoreAuditInput struct {
	StoreId uint `json:"store_id"`
	StoreCreateInput
	AuditBuyerStore AuditBuyerStore `json:"audit_buyer_store"      `
}

type AuditBuyerStore struct {
	// -----------------------------------------------------------------------------------------------------------------
	// 商户法人信息
	// -----------------------------------------------------------------------------------------------------------------
	//legalName	法人姓名	String	是	128	请填写法人对应身份证件的姓名。
	LegalName string `json:"legal_name"                v:"required|max-length:128"`
	//legalLicenceType	法人证件类型	String	否	32	ID_CARD(法人身份证)FPRP(外国人永久居留身份证)PASSPORT(护照)HM_VISITORPASS(港澳居民往来内地通行证)TAIWAN(台胞证)SOLDIER(士兵证)OFFICERS(军官证)不填默认法人身份证ID_CARD
	LegalLicenceType string `json:"legal_licence_type" v:"in:ID_CARD"`
	//legalLicenceNo	法人证件号码	String	是	256	请填写法人对应身份证件号码。
	LegalLicenceNo string `json:"legal_licence_no"     v:"required|max-length:256"`
	//legalLicenceFrontUrl	法人证件人像面照片	String	是	256	请上传带有人像面的法人证件照片。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceFrontUrl string `json:"legal_licence_front_url"  v:"required|url|max-length:256"`
	//legalLicenceBackUrl	法人证件非人像面照片	String	是	256	如为身份证，请上传国徽面照片；如为港澳台通行证，请上传人像面反面照片；如为护照，再次上传人像面照片即可。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceBackUrl string `json:"legal_licence_back_url"    v:"required|url|max-length:256"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 搜索供应商列表
// ---------------------------------------------------------------------------------------------------------------------

type SearchStoreListInput struct {
	ml.BaseList
	TimeRange

	Search  string `json:"search"  `
	StoreId []uint `json:"store_id"                  ` // 店铺编号

	ShowStoreInfoFlag bool `json:"show_store_info_flag"` // 是否展示店铺信息

	// 是否展示关注信息；当展示ShowFavoriteFlag时，使用StoreType，FStoreType
	ShowFavoriteFlag bool          `json:"show_favorite_flag"`         // 是否展示关注信息
	StoreType        StoreTypeEnum `json:"store_type"                ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	FStoreType       StoreTypeEnum `json:"f_store_type"              ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
}

type SearchFavoritesListInput struct {
	ml.BaseList
	TimeRange

	Search  string `json:"search"  `
	StoreId []uint `json:"store_id"                  ` // 店铺编号

	StoreType  StoreTypeEnum `json:"store_type"                ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	FStoreType StoreTypeEnum `json:"f_store_type"              ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
}

type SearchStoreVo struct {
	StoreVo
	FavoriteNum int  `json:"favorite_num"  ` // 关注采购商数量
	IsFavorite  bool `json:"is_favorite" `   // 是否收藏
}

type SearchStoreListOutput struct {
	Items   []*SearchStoreVo // 列表
	Page    int              // 分页号码
	Total   int              // 总页数
	Records int              // 数据总数
	Size    int              // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 供应商店铺信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerStoreInfo struct {
	SearchStoreVo
	PartnerNum int `json:"partner_num"  ` // 合作者数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺管理
// ---------------------------------------------------------------------------------------------------------------------

// MyStoreInfoDetailVo 店铺详情
type MyStoreInfoDetailVo struct {
	StoreVo
}

type StoreVoInput struct {
	ml.BaseList
	TimeRange

	Search string `json:"search"  `
}

// StoreVoListByUserOutput 店铺列表
type StoreVoListByUserOutput struct {
	Items []*StoreVo // 列表
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺管理
// ---------------------------------------------------------------------------------------------------------------------

type GlobalStoreInput struct {
	ml.BaseList
	TimeRange

	Search       string          `json:"search"  `
	StoreType    []StoreTypeEnum `json:"store_type"` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	NotInStoreId []uint          `json:"not_in_store_id"`
}
type GlobalStoreListOutput ml.Pagination[*StoreVo]

type GlobalCoStoreInput struct {
	ml.BaseList
	TimeRange

	Search         string `json:"search"  `
	StoreId        uint   `json:"store_id"`
	IsHideCustomer bool   `json:"is_hide_customer"`
}
type GlobalCoStore struct {
	StoreVo
	IsCustomer bool `json:"is_customer"`
	IsApply    bool `json:"is_apply"`
}

// GlobalCoStoreListOutput 店铺列表
type GlobalCoStoreListOutput ml.Pagination[*GlobalCoStore]

// ---------------------------------------------------------------------------------------------------------------------
//
// ---------------------------------------------------------------------------------------------------------------------

type StoreInvoiceListInput struct {
	ml.BaseList
	Where do.StoreInvoice // 查询条件
}

type StoreInvoiceListOutput struct {
	Items   []*entity.StoreInvoice // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type StoreFavoritesListInput struct {
	ml.BaseList
	Where do.StoreFavorites // 查询条件
}

type StoreFavoritesListOutput struct {
	Items   []*entity.StoreFavorites // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type StoreVo struct {
	StoreBaseVo
	StoreInfo *StoreInfoVo `json:"store_info"  ` // 店铺信息
}

// StoreBaseVo 店铺信息
type StoreBaseVo struct {
	StoreId      uint   `json:"store_id"                  ` // 店铺编号
	StoreName    string `json:"store_name"                ` // 店铺名称
	StoreGradeId uint   `json:"store_grade_id"            ` // 店铺等级
	StoreLogo    string `json:"store_logo"                ` // 店铺logo
	StoreType    uint   `json:"store_type"                ` // 店铺类型
}

// StoreInfoVo 店铺信息
type StoreInfoVo struct {
	StoreId      int64  `json:"store_id"                 `  // 店铺编号
	StoreNumber  string `json:"store_number"              ` // 客户编码
	StoreStateId int    `json:"store_state_id"           `  // 店店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
	StoreCertId  int    `json:"store_cert_id"           `   // 店铺资料认证状态(ENUM): 3210-未认证;   [3220-初次认证中;  3225 -重新认证中] 认证中;  3230-已认证

	StoreProvinceId int64  `json:"store_province_id"        ` // 省份
	StoreProvince   string `json:"store_province"           ` // 省份
	StoreCityId     int64  `json:"store_city_id"            ` // 市
	StoreCity       string `json:"store_city"               ` // 市
	StoreCountyId   int64  `json:"store_county_id"          ` // 县区
	StoreCounty     string `json:"store_county"             ` // 县区
	StoreAddress    string `json:"store_address"            ` // 店铺详细地址

	CompanyPhone       string `json:"company_phone"            ` // 店铺电话
	CompanyIntl        string `json:"company_intl"             ` // 电话国家码
	CompanyContacter   string `json:"company_contacter"        ` // 联系人
	CompanyLegalPerson string `json:"company_legal_person"     ` // 法人

	CreatorStoreId   uint             `json:"creator_store_id"             ` // 注册者实体ID （自主注册-回填store_id; 代注册-回填代注册者store_id; 颖链后台注册-回填0）
	CertifierStoreId uint             `json:"certifier_store_id"           ` // 认证者实体ID （第三方认证-回填代认证者store_id; 颖链后台认证-回填0）
	OwnerUserId      uint             `json:"owner_user_id"                ` // 店铺/门店/公司的所属者Owner，唯一主账号的user_id
	VisibleScope     VisibleScopeEnum `json:"visible_scope"`
}

// StoreBaseTradeVo 卖家店铺交易信息
type StoreBaseTradeVo struct {
	StoreBaseVo
	TradeNum uint64 `json:"trade_num"` // 交易次数
}

// StoreTransportItemVo 店铺运输项目视图对象
type StoreTransportItemVo struct {
	entity.StoreTransportType
	Item *entity.StoreTransportItem `json:"item,omitempty"`
}

type StoreResourceListInput struct {
	ml.BaseList
	Where do.StoreResource // 查询条件
}

type StoreResourceListOutput struct {
	Items   []*entity.UserResource // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type StoreResourceListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}

type StorePayListInput struct {
	ml.BaseList
	Where do.StorePay // 查询条件
}

type StorePayListOutput struct {
	Items   []*entity.StorePay // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type StorePayListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 审核
// ---------------------------------------------------------------------------------------------------------------------

type StoreAuditInput struct {
	StoreId     uint           `json:"store_id"`
	State       StoreStateEnum `json:"state"`        // 审核状态
	AuditRemark string         `json:"audit_remark"` // 审核备注
}

type StoreStatisticsInput struct {
	StartTime *gtime.Time   `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	EndTime   *gtime.Time   `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	StoreType StoreTypeEnum `json:"store_type"                ` // 店铺类型(ENUM): 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
}
type StoreStatisticsOutput struct {
	AAuCount            int // A类活跃用户数
	BAuCount            int // B类活跃用户数
	CAuCount            int // C类活跃用户数
	InAuCount           int // 非活跃用户数
	WithoutPayUserCount int // 未支付用户数
	NewUserCount        int // 新增用户数
	TotalUserCount      int // 全部用户数
}

type StoreManageListInput struct {
	ml.BaseList
	Where          StoreManageListVo // 查询条件
	StoreNameLike  string
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	EndTime        *gtime.Time `json:"end_time"   dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ActiveUserType string      `json:"active_user_type"  where:"EQ"     `
	StoreType      int         `json:"store_type"                ` // 店铺类型: 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
	StoreIsOpen    *bool
}

type StoreManageListOutput = ml.Pagination[*StoreManageListVo]

type StoreManageListVo struct {
	StoreId                uint   `json:"store_id"              `               // 店铺编号
	StoreName              string `json:"store_name"            `               // 店铺名称
	StoreAddress           string `json:"store_address"            `            // 店铺地址
	CompanyContacter       string `json:"company_contacter"            `        // 店铺联系人
	CompanyPhone           string `json:"company_phone"            `            // 店铺联系电话
	CompanyBusinessLicense string `json:"company_business_license"            ` // 店铺营业执照
	CompanyCode            string `json:"company_code"            `             // 店铺推荐码

	StoreType       uint   `json:"store_type"               `  // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       string `json:"store_logo"               `  // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        `  // 省份
	StoreProvince   string `json:"store_province"           `  // 省份
	StoreCityId     int64  `json:"store_city_id"            `  // 市
	StoreCity       string `json:"store_city"               `  // 市
	StoreCountyId   int64  `json:"store_county_id"          `  // 县区
	StoreCounty     string `json:"store_county"             `  // 县区
	StoreStateId    string `json:"store_state_id"          `   //审核状态
	StoreIsOpen     bool   `json:"store_is_open"             ` //禁用、启用状态

	CompanyNature string `json:"company_nature"             ` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"               ` // 公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo string `json:"company_exp_info"               ` // 额外信息

	//CompanyIntl      string `json:"company_intl"      v:"required#请输入法人姓名"` // 电话国家码

	//CompanyLegalPerson     string `json:"company_legal_person"     v:"required#请输入法人姓名"`     // 公司法人
	//CompanyIdcard          string `json:"company_idcard"           v:"required#请输入身份证"`      // 公司法人省份证
	IsEnableAudit        bool   `json:"is_enable_audit"             ` //给供应商开启认证审核特权，开启，则其添加的采购商免认证审核
	CompanyDoorheadPhoto string `json:"company_doorhead_photo"   `    // 门头照
}

// ---------------------------------------------------------------------------------------------------------------------
// 地址
// ---------------------------------------------------------------------------------------------------------------------

type StoreAddressListInput struct {
	ml.BaseList
	TimeRange
	Search      string `json:"search"`
	SsType      uint   `json:"ss_type"        ` // 地址类型(ENUM):0-发货地址;1-收获地址
	SsIsDefault bool   `json:"ss_is_default"  ` // 默认地址(ENUM):0-否;1-是
	StoreId     uint   `json:"store_id"       ` // 所属店铺
	CustomerId  uint   `json:"customer_id"`
}
type StoreAddressListOutput ml.Pagination[*entity.StoreShippingAddress]

type SellerResourceOutput struct {
	Balance       float64
	FrozenBalance float64
}

// ---------------------------------------------------------------------------------------------------------------------
// 费用订阅申请详情
// ---------------------------------------------------------------------------------------------------------------------

type FeeApplyAddInput struct {
	Cfg     *interface{} `json:"cfg"`
	StoreId uint         `json:"store_id"                  ` // 店铺编号

	AdminId   uint             `json:"-"`
	ApplyFrom FeeApplyFromEnum `json:"-"`
}

type FeeApplyDetail struct {
	entity.StoreFeeApply
	//CfgVo *StoreConfigFeeOutput `json:"cfg_vo"`
}
type FeeApplyListInput struct {
	ml.BaseList
	TimeRange

	Search    string              `json:"search"  `
	State     []FeeApplyStateEnum `json:"state"`
	StoreId   uint                `json:"storeId"`    // 店铺编号
	ApplyFrom []FeeApplyFromEnum  `json:"apply_from"` // 申请来源：颖链客服申请 y2y,供应商申请 s2y
}
type FeeApplyListVo struct {
	entity.StoreFeeApply
	//CfgVo         *StoreConfigFeeOutput `json:"cfg_vo"`
	SellerStore   *StoreBaseVo `json:"seller_store"`
	AdminNickname string       `json:"admin_nickname"          ` // 用户昵称
}
type FeeApplyListOutput ml.Pagination[*FeeApplyListVo]

type SellerPlatformFeeFeeConfig struct {
	// 软件订阅
	PlatformFeeEnable  bool  `json:"platform_fee_enable"   ` // 状态
	PlatformFeeIsTrial bool  `json:"platform_fee_is_trial" ` // 是否试用
	PlatformFeeStartAt int64 `json:"platform_fee_start_at" ` // 生效日期
	PlatformFeeEndAt   int64 `json:"platform_fee_end_at"   ` // 截至日期

	// 账号管理费
	StorageFeeEnable  bool  `json:"storage_fee_enable"   ` // 账号管理费，状态
	StorageFeeStartAt int64 `json:"storage_fee_start_at" ` // 账号管理费，生效日期
	StorageFeeEndAt   int64 `json:"storage_fee_end_at"   ` // 账号管理费，截至日期

	AccountMax        uint `json:"account_max" ` // 最大账号数
	DefaultAccountMax uint `json:"default_account_max"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 供应商付费服务列表
// ---------------------------------------------------------------------------------------------------------------------

type ConvPayChannelInput struct {
	PaymentChannelId uint
	IsWechatB2B      bool
}

type StoreFeeListInput struct {
	ml.BaseList
	TimeRange

	Search  string `json:"search"  `
	StoreId []uint `json:"storeId"` // 店铺编号
}
type StoreFeeListVo struct {
	StoreInfoVo
	SellerStore *StoreBaseVo `json:"seller_store"`

	PlatformFeeEnable bool `json:"platform_fee_enable"        key:"fee.platform_fee_enable"` // 软件订阅，状态
	BaseSrvFeeEnable  bool `json:"base_srv_fee_enable" key:"fee.base_srv_fee_enable"`        // 交易服务费，状态
	DepositEnable     bool `json:"deposit_enable"   key:"fee.deposit_enable"   desc:"是否开启"`  // 状态
}
type StoreFeeListOutput ml.Pagination[*StoreFeeListVo]

// ---------------------------------------------------------------------------------------------------------------------
// 供应商付费服务详情列表
// ---------------------------------------------------------------------------------------------------------------------

type StoreFeeSrvListInput struct {
	ml.BaseList
	TimeRange

	Search  string `json:"search"  `
	SrvId   string `json:"srv_id"`
	StoreId uint   `json:"storeId"` // 店铺编号
}
type StoreFeeSrvListVo struct {
	entity.StoreFee
	Cfg         *FeeSrvAddCfg `json:"cfg"`
	SellerStore *StoreBaseVo  `json:"seller_store"`
}
type StoreFeeSrvListOutput ml.Pagination[*StoreFeeSrvListVo]

// ---------------------------------------------------------------------------------------------------------------------
// 供应商付费服务新增
// ---------------------------------------------------------------------------------------------------------------------

type PlatformFee struct {
	// 平台使用费
	PlatformFeeEnable  bool  `json:"platform_fee_enable"   key:"fee.platform_fee_enable"   desc:"是否开启"` // 状态
	PlatformFeeIsTrial bool  `json:"platform_fee_is_trial" key:"fee.platform_fee_is_trial" desc:"是否试用"` // 是否试用
	PlatformFeeStartAt int64 `json:"platform_fee_start_at" key:"fee.platform_fee_start_at" desc:"生效日期"` // 生效日期
	PlatformFeeEndAt   int64 `json:"platform_fee_end_at"   key:"fee.platform_fee_end_at"   desc:"截至日期"` // 截至日期,-1 表示永久有效
	AccountMax         uint  `json:"account_max"           key:"fee.account_max"       desc:"最大账号数"`
}
type BaseSrvFee struct {
	// 平台基础服务费
	BaseSrvFeeEnable   bool  `json:"base_srv_fee_enable"    key:"fee.base_srv_fee_enable"   desc:"是否开启"`  // 状态
	BaseSrvFeeGiftTime int64 `json:"base_srv_fee_gift_time" key:"fee.base_srv_fee_gift_time" desc:"赠送时间"` // 赠送时间（s）
	BaseSrvFeeStartAt  int64 `json:"base_srv_fee_start_at"  key:"fee.base_srv_fee_start_at" desc:"生效时间"`  // 生效时间
	BaseSrvFeeEndAt    int64 `json:"base_srv_fee_end_at"    key:"fee.base_srv_fee_end_at"   desc:"截至日期"`  // 截至日期,-1 表示永久有效

	BalancePayFee  float64 `json:"balance_pay_fee"        key:"fee.balance_pay_fee"       desc:"余额支付服务费"    v:"min:0.23#余额支付服务费不能小于0.23"`           // 单位（%）
	BankPayFee     float64 `json:"bank_pay_fee"           key:"fee.bank_pay_fee"          desc:"银行转账支付服务费" v:"min:0.23#银行转账支付服务费不能小于0.23"`          // 单位（%）
	AlipayH5PayFee float64 `json:"alipay_h5_pay_fee"      key:"fee.alipay_h5_pay_fee"     desc:"支付宝H5支付服务费" v:"min:0.23#支付宝H5支付服务费不能小于0.23"`        // 单位（%）
	WxH5PayFee     float64 `json:"wx_h5_pay_fee"          key:"fee.wx_h5_pay_fee"         desc:"微信H5支付服务费"   v:"min:0.23#微信H5支付服务费不能小于0.23"`        // 单位（%）
	WxB2bPayFee    float64 `json:"wx_b2b_pay_fee"         key:"fee.wx_b2b_pay_fee"        desc:"微信小程序B2B支付服务费"  v:"min:0.25#微信小程序B2B支付服务费不能小于0.25"` // 单位（%）
	WxB2cPayFee    float64 `json:"wx_b2c_pay_fee"         key:"fee.wx_b2c_pay_fee"        desc:"微信小程序B2C支付服务费"  v:"min:0.6#微信小程序B2C支付服务费不能小于0.6"`   // 单位（%）

}
type DepositFee struct {
	// 诚信经营保证金
	DepositEnable bool    `json:"deposit_enable"   key:"fee.deposit_enable"   desc:"是否开启"` // 状态
	DepositAmount float64 `json:"deposit_amount"   key:"fee.deposit_amount"   desc:"是否开启"` // 金额
}
type FeeSrv struct {
	// 平台使用费
	PlatformFeeEnable  bool  `json:"platform_fee_enable"   key:"fee.platform_fee_enable"   desc:"是否开启"` // 状态
	PlatformFeeIsTrial bool  `json:"platform_fee_is_trial" key:"fee.platform_fee_is_trial" desc:"是否试用"` // 是否试用
	PlatformFeeStartAt int64 `json:"platform_fee_start_at" key:"fee.platform_fee_start_at" desc:"生效日期"` // 生效日期
	PlatformFeeEndAt   int64 `json:"platform_fee_end_at"   key:"fee.platform_fee_end_at"   desc:"截至日期"` // 截至日期,-1 表示永久有效
	AccountMax         uint  `json:"account_max"           key:"fee.account_max"       desc:"最大账号数"`
	DefaultAccountMax  uint  `json:"default_account_max"   key:"fee.default_account_max"       desc:"最大账号数"`
	// 平台基础服务费
	BaseSrvFeeEnable   bool  `json:"base_srv_fee_enable"    key:"fee.base_srv_fee_enable"   desc:"是否开启"`  // 状态
	BaseSrvFeeGiftTime int64 `json:"base_srv_fee_gift_time" key:"fee.base_srv_fee_gift_time" desc:"赠送时间"` // 赠送时间（s）
	BaseSrvFeeStartAt  int64 `json:"base_srv_fee_start_at"  key:"fee.base_srv_fee_start_at" desc:"生效时间"`  // 生效时间
	BaseSrvFeeEndAt    int64 `json:"base_srv_fee_end_at"    key:"fee.base_srv_fee_end_at"   desc:"截至日期"`  // 截至日期,-1 表示永久有效

	BalancePayFee  float64 `json:"balance_pay_fee"        key:"fee.balance_pay_fee"       desc:"余额支付服务费"`       // 单位（%）
	BankPayFee     float64 `json:"bank_pay_fee"           key:"fee.bank_pay_fee"          desc:"银行转账支付服务费"`     // 单位（%）
	AlipayH5PayFee float64 `json:"alipay_h5_pay_fee"      key:"fee.alipay_h5_pay_fee"     desc:"支付宝H5支付服务费"`    // 单位（%）
	WxH5PayFee     float64 `json:"wx_h5_pay_fee"          key:"fee.wx_h5_pay_fee"         desc:"微信H5支付服务费"`     // 单位（%）
	WxB2bPayFee    float64 `json:"wx_b2b_pay_fee"         key:"fee.wx_b2b_pay_fee"        desc:"微信小程序B2B支付服务费"` // 单位（%）
	WxB2cPayFee    float64 `json:"wx_b2c_pay_fee"         key:"fee.wx_b2c_pay_fee"        desc:"微信小程序B2C支付服务费"` // 单位（%）

	// 诚信经营保证金
	DepositEnable bool    `json:"deposit_enable"   key:"fee.deposit_enable"   desc:"是否开启"` // 状态
	DepositAmount float64 `json:"deposit_amount"   key:"fee.deposit_amount"   desc:"是否开启"` // 金额

}
type FeeSrvAddCfg struct {
	PlatformFee
	BaseSrvFee
	DepositFee
}
type FeeSrvAddInput struct {
	Cfg     *FeeSrvAddCfg `json:"cfg"`
	StoreId uint          `json:"store_id" v:"required#请输入供应商编号"` // 店铺编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 收费项目
//主要的，技术服务费，交易服务费？
//余额支付手续费 + 颖链的手续费 0.0023
//银行转账支付手续费 + 颖链的手续费 0.0023
//支付宝 H5 手续费 + 颖链的手续费 0.0023
//微信 H5 手续费 + 颖链的手续费 0.0023
//微信 B2B 手续费 + 颖链的手续费 0.0025
//微信 B2C 手续费 + 颖链的手续费 0.006
// ---------------------------------------------------------------------------------------------------------------------

type YlPayRatioCfg struct {
	YlBaseSrvRatio  float64 // 颖链基础服务费
	PayChannelRatio float64 // 支付渠道手续费
}
