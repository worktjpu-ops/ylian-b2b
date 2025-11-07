package consts

const (
	ServerRoot    = "https://openapi.yeepay.com/yop-center"
	YosServerRoot = "https://yos.yeepay.com/yop-center"

	HeaderAuthorization = "Authorization"
	HeaderRequestID     = "x-yop-request-id"  // 请求唯一标识，每笔请求不同，推荐使用 UUID
	HeaderAppKey        = "x-yop-appkey"      // 应用标识
	HeaderSdkLang       = "x-yop-sdk-langs"   // sdk 语言(如：java/python/go)
	HeaderSdkVersion    = "x-yop-sdk-version" // sdk 版本号，自实现目前统一使用 4.0.0
	HeaderContentSha256 = "x-yop-content-sha256"

	HeaderSign          = "x-yop-sign"
	HeaderHashCrc64Ecma = "x-yop-hash-crc64ecma"
	// 可选
	HeaderUserAgent = "User-Agent"
	HeaderDate      = "x-yop-date"       // 日期串，ISO 8601 规范（格式：yyyyMMddTHHmmssZ，如：20190127T061525Z）
	HeaderSessionID = "x-yop-session-id" // 请求会话标识，应用重启前只需要初始化一次，推荐使用 UUID

	Authorization    = "YOP-RSA2048-SHA256"
	RsaSignatureType = "YOP-SHA256-RSA2048"
	// PlatformPubKey 易宝公钥
	PlatformPubKey = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA6p0XWjscY+gsyqKRhw9MeLsEmhFdBRhT2emOck/F1Omw38ZWhJxh9kDfs5HzFJMrVozgU+SJFDONxs8UB0wMILKRmqfLcfClG9MyCNuJkkfm0HFQv1hRGdOvZPXj3Bckuwa7FrEXBRYUhK7vJ40afumspthmse6bs6mZxNn/mALZ2X07uznOrrc2rk41Y2HftduxZw6T4EmtWuN2x4CZ8gwSyPAW5ZzZJLQ6tZDojBK4GZTAGhnn3bg5bBsBlw2+FLkCQBuDsJVsFPiGh/b6K/+zGTvWyUcu+LUj2MejYQELDO3i2vQXVDk7lVi2/TcUYefvIcssnzsfCfjaorxsuwIDAQAB"

	AggPayTutelagePrePay = "/rest/v1.0/aggpay/tutelage/pre-pay" // 聚合支付托管下单
	AggPayPrePay         = "/rest/v1.0/aggpay/pre-pay"          // 聚合支付统一下单
	CloseAggPayOrder     = "/rest/v1.0/aggpay/close-order"
	QueryWechatConfig    = "/rest/v2.0/aggpay/wechat-config/query" // 公众号配置查询
	AddWechatConfig      = "/rest/v2.0/aggpay/wechat-config/add"   // 公众号配置接口

	OpenAccountBook     = "/rest/v2.0/account/account-manage/account/open"
	QueryAccountBook    = "/rest/v1.0/account/account-manage/account/query"
	RefundAccountBook   = "/rest/v1.0/account/account-book/refund"
	AccountBookPayOrder = "/rest/v1.0/account/enterprise/account-book-pay/order"
	QueryAccountBalance = "/rest/v1.0/account/balance/query"
	QueryAccountInfo    = "/rest/v1.0/account/accountinfos/query"

	QueryOrder       = "/rest/v1.0/trade/order/query"
	TradeRefund      = "/rest/v1.0/trade/refund"
	QueryTradeRefund = "/rest/v1.0/trade/refund/query"
	ApplyDivide      = "/rest/v1.0/divide/apply"
	QueryDivide      = "/rest/v1.0/divide/query"
	CompleteDivide   = "/rest/v1.0/divide/complete"
	BackDivide       = "/rest/v1.0/divide/back"

	BankTransferPay   = "/rest/v1.0/frontcashier/bank-transfer/pay"
	QueryBankTransfer = "/rest/v1.0/frontcashier/bank-transfer/query"
	RequestBindCard   = "/rest/v2.1/frontcashier/bindcard/request"
	ConfirmBindCard   = "/rest/v2.0/frontcashier/bindcard/confirm"
	ResendSMSBindCard = "/rest/v2.0/frontcashier/bindcard/resendsms"
	RequestBindPay    = "/rest/v1.0/frontcashier/bindpay/request"
	RequestUnBindCard = "/rest/v1.0/frontcashier/bindcard/unbindcard"
	GetCardBinInfo    = "/rest/v1.0/frontcashier/getcardbin"

	// 入网
	RegisterMerchant      = "/rest/v2.0/mer/register/contribute/merchant"
	RegisterMicroMerchant = "/rest/v2.0/mer/register/contribute/micro"
	QueryRegisterMerchant = "/rest/v2.0/mer/register/query"
	RepeatMerchantNotify  = "/rest/v2.0/mer/notify/repeat"

	AuthOCRIdCard = "/rest/v1.0/auth/ocr/idcard"

	MerchantUploadFile = "/yos/v1.0/sys/merchant/qual/upload"
)

// 支付方式
const (
	PayWayUserScan              = "USER_SCAN"          // 用户扫码
	PayWayMiniProgram           = "MINI_PROGRAM"       // 小程序支付
	PayWayWechatOfficialAccount = "WECHAT_OFFIACCOUNT" // 微信公众号
	PayWayAlipayLife            = "ALIPAY_LIFE"        // 支付宝生活号
	PayWayJsPay                 = "JS_PAY"             // JS支付
	PayWaySdkPay                = "SDK_PAY"            // SDK支付
	PayWayH5Pay                 = "H5_PAY"             // H5支付
	PayWayUnconsciousPay        = "UNCONSCIOUS_PAY"    // 云微无感支付
	PayWayDirectPay             = "DIRECT_PAY"         // 云微直接支付
)

// 支付渠道
const (
	PayChannelWechat       = "WECHAT"           // 微信
	PayChannelAlipay       = "ALIPAY"           // 支付宝
	PayChannelUnion        = "UNION"            // 银联
	PayChannelDcep         = "DCEP"             // 数字人民币
	PayChannelBankTransfer = "BANKTRANSFERPAY"  // 银行转账支付
	PayChannelMoney        = "ACCOUNT_BOOK_PAY" // 记帐簿支付
)

// PaySceneOffline 统一线下支付
const PaySceneOffline = "OFFLINE"

// 入住商户签约类型
const (
	SignTypeIndividual  = "INDIVIDUAL"  // 个体工商户
	SignTypeEnterprise  = "ENTERPRISE"  // 企业
	SignTypeInstitution = "INSTITUTION" // 事业单位
	SignTypeCommunity   = "COMMUNITY"   // 社会团体
)

// 证件类型
const (
	DocTypeIdCard        = "ID_CARD"        // 身份证
	DocTypeFprp          = "FPRP"           // 外国人永久居留身份证
	DocTypePassport      = "PASSPORT"       // 护照
	DocTypeHmVisitorpass = "HM_VISITORPASS" // 港澳居民往来内地通行证
	DocTypeTaiwan        = "TAIWAN"         // 台胞证
	DocTypeSoldier       = "SOLDIER"        // 士兵证
	DocTypeOfficers      = "OFFICERS"       // 军官证
)

// 分账类型
const (
	FundProcessTypeDelaySettle = "DELAY_SETTLE" // 需要分账
	FundProcessTypeRealTime    = "REAL_TIME"    // 不需要分账
)

// 签约（入网）商户类型
const (
	SettledMerchant = "SETTLED_MERCHANT" // 入驻商户, 也可以分账的
	ShareMerchant   = "SHARE_MERCHANT"   // 分账商户
)
