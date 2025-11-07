package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
	"yinglianai.com/utility/yeepay"
)

// UserPointsVo 用户积分
type UserPointsVo struct {
	UserId        uint    `json:"user_id,omitempty"`         // 所属用户
	Points        float64 `json:"points,omitempty"`          // 积分
	PointsTypeId  uint    `json:"points_type_id,omitempty"`  // 积分类型
	PointsLogDesc string  `json:"points_log_desc,omitempty"` // 描述
	UserIdOther   uint    `json:"user_id_other,omitempty"`   // 相关用户
	OrderId       string  `json:"order_id,omitempty"`        // 订单编号
	StoreId       uint    `json:"store_id,omitempty"`        // 卖家店铺编号
}

// ExperienceVo 操作用户经验对象
type ExperienceVo struct {
	UserId    uint    `json:"user_id"    dc:"用户编号"`  // 用户编号
	Exp       float64 `json:"exp"        dc:"经验值"`   // 经验值
	ExpTypeId uint    `json:"exp_type_id" dc:"等级编号"` // 等级编号
	Desc      string  `json:"desc"       dc:"描述"`    // 描述
}

type SignInfoOutput struct {
	ContinueSignDays int           `json:"continue_sign_days"` // 连续签到天数
	SignDayArr       []string      `json:"sign_day_arr"`       // 签到日期数组
	SignList         []PointStepVo `json:"sign_list"`          // 签到列表
	TodayIsSign      int           `json:"today_is_sign"`      // 今日是否签到
}

// PointStepVo 签到信息对象
type PointStepVo struct {
	Times     string `json:"times"`     // 时间
	Days      int    `json:"days"`      // 天数
	Multiples string `json:"multiples"` // 倍数
	ValueStr  string `json:"value_str"` // 前端映射 天数或倍数
}

type WalletRechargeLeveVo struct {
	RechargeLevelId    int64       `json:"recharge_level_id"          orm:"recharge_level_id"          ` // 编号
	RechargeLevelName  string      `json:"recharge_level_name"        orm:"recharge_level_name"        ` // 额度名称
	RechargeLevelValue int64       `json:"recharge_level_value"       orm:"recharge_level_value"       ` // 充值额度
	RechargeLevelTime  *gtime.Time `json:"recharge_level_time"        orm:"recharge_level_time"        ` // 修改时间
}

type WalletRechargeLevelListInput struct {
}

type WalletRechargeLevelListOutput ml.Pagination[*WalletRechargeLeveVo]

type WalletWithdrawInput YopRefundBalanceInput

type WalletWithdrawOutput YopRefundBalanceOutput

type WalletWithdrawRefundNotifyInput struct {
	NotifyContent []byte // 通知内容
	RefundResult  *yeepay.RefundResultNotify
}

type WalletWithdrawRefundNotifyOutput struct{}

type WalletBalanceOutput struct {
	Balance float64 `json:"balance" dc:"余额"`
}

type WalletRechargeCreateOutput struct {
	OrderId       string `json:"order_id"`
	AccountBookNo string `json:"account_book_no" dc:"被充值号码"`
}

type ApplyTradeDivideInput struct {
	CombineId     string // 组合订单编号
	OrderIds      string // 订单编号 可能多个
	UniqueOrderNo string // yop 订单号
}

type YopAccountBookInput struct {
	MerchantNo    string // 商户号
	AccountBookNo string // 账本号
}

type YopAccountBookOutput yeepay.QueryAccountBookRes

type YopAccountInfoOutput yeepay.QueryAccountInfoRes

type SellerConsumeRecordVo struct {
	OrderId   string       `json:"order_id"`
	StoreId   uint         `json:"store_id" orm:"buyer_store_id"`
	Store     *StoreBaseVo `json:"store"`
	CreatedAt *gtime.Time  `json:"create_time"`
	Amount    float64      `json:"amount"`
}

type SellerConsumeRecordPCVo struct {
	OrderId          string            `json:"order_id"` //订单编号，支付单号
	OrderInfo        *entity.OrderInfo `json:"order_info"`
	OrderBase        *entity.OrderBase `json:"order_base"`
	StoreId          uint              `json:"store_id" orm:"buyer_store_id"` //客户门店ID
	Store            *StoreBaseVo      `json:"store"`                         //客户门店信息
	CreatedAt        *gtime.Time       `json:"created_at"`                    //创建时间
	Amount           float64           `json:"amount"`                        //金额明细（元）
	DealStatus       uint              `json:"deal_status"`                   //交易状态
	TradeTitle       string            `json:"trade_title"`                   //交易名称
	TradeTypeId      uint              `json:"trade_type_id"`                 //交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;
	PaymentChannelId uint              `json:"payment_channel_id"`            //1403-微信支付; 1401-支付宝支付; 1404-白条支付; 1422-线下支付; 1406-余额支付; 1413-积分支付; 1418-银行app支付;
	PaymentTypeId    uint              `json:"payment_type_id"`               //支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
}

type SellerAccountListPCVo struct {
	CreatedAt     *gtime.Time `json:"created_at"`     //创建时间
	IncomeAmount  float64     `json:"income_amount"`  //本期收入（元）
	ExpenseAmount float64     `json:"expense_amount"` //本期支出（元）
	StartAmount   float64     `json:"start_amount"`   //期初金额（元）
	EndAmount     float64     `json:"end_amount"`     //期末金额（元）
	AccountType   uint        `json:"account_type"`   //账户名
}

type SellerAccountDetailPCVo struct {
	Amount float64 `json:"amount"` // 金额（元）
	Num    uint    `json:"num"`    // 次数（笔数）
	Type   uint    `json:"type"`   // 入账类型（收入类型/支出类型）
}

type SellerStatementRecordPCVo struct {
	AccountType   uint         `json:"account_type"`    // 账号名
	PaymentTypeId uint         `json:"payment_type_id"` // 结算方式
	RecordTime    uint         `json:"record_time"`     // 入账时间
	OrderId       string       `json:"order_id"`        // 订单号、支付流水号
	Store         *StoreBaseVo `json:"store"`           // 门店
	TradeType     uint         `json:"trade_type"`      // 交易类型
	StoreId       uint         `json:"store_id"`        // 往来对象
	IncomeAmount  float64      `json:"income_amount"`   // 收入金额（元）
	ExpenseAmount float64      `json:"expense_amount"`  // 支出金额（元）
	RecordTitle   string       `json:"record_title"`    // 备注信息
}

type SellerAccountIncomeExpanse struct {
	IncomeAmount  float64 `json:"income_amount"`  //收入金额（元）
	ExpenseAmount float64 `json:"expense_amount"` //支出金额（元）
}

type SellerAccountStartEnd struct {
	StartAmount float64 `json:"start_amount"` //期初金额（元）
	EndAmount   float64 `json:"end_amount"`   //期末金额（元）
}

type SellerConsumeRecordListInput struct {
	StoreId    uint `json:"store_id"`
	RecordType string
	PaginationInput
}

type SellerConsumeRecordPCListInput struct {
	StoreId    uint `json:"store_id"`
	RecordType string
	DealStatus uint
	StartTime  *gtime.Time
	EndTime    *gtime.Time
	OrderId    string
	PaginationInput
}

type SellerAccountListPCInput struct {
	StoreId   uint   `json:"store_id"`
	TimeType  string `json:"time_type"`
	StartTime *gtime.Time
	EndTime   *gtime.Time
	PaginationInput
}

type SellerAccountDetailPCInput struct {
	StoreId        uint   `json:"store_id"`
	Account        string `json:"account"`
	StartTime      *gtime.Time
	EndTime        *gtime.Time
	BuyerStoreName string `json:"buyer_store_name"`
	OrderId        string `json:"order_id"`
}

type SellerAccountRecordListPCInput struct {
	StoreId uint `json:"store_id"`
	PaginationInput
	Account        string      `json:"account" d:"all" v:"required|in:all,balance#请输入查询方式" dc:"全部账号：all 店铺余额账号:balance"`
	TradeType      uint        `json:"trade_type" d:"0" v:"required|in:0,1001,2001#请输入查询方式" dc:"全部-0; 实际订单销售收入:1001  订单手续费：2001"`
	PaymentTypeId  uint        `json:"payment_type_id"  dc:"1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;" ` // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	StartTime      *gtime.Time `json:"start_time" dc:"开始时间"`
	EndTime        *gtime.Time `json:"end_time" dc:"结束时间"`
	OrderId        string      `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
	BuyerStoreName string      `json:"buyer_store_name" dc:"往来对象"`
}

type SellerAccountRecordDetailPCInput struct {
	StoreId uint   `json:"store_id"`
	OrderId string `json:"order_id" dc:"订单编号，退款编号，支付流水编号"`
}

type SellerAccountTimeline struct {
	Key  string  `json:"x"`
	Val  float64 `json:"y"`
	Val2 float64 `json:"z"`
}

type SellerConsumeRecordListOutput = ml.Pagination[*SellerConsumeRecordVo]

type SellerConsumeRecordPCListOutput = ml.Pagination[*SellerConsumeRecordPCVo]

type SellerAccountDownloadPCOutput = struct {
}

type SellerRecordDownloadPCOutput = struct {
}

type SellerStatementRecordDetailPCOutput = struct {
	AccountType   uint              `json:"account_type"` //账户
	PaymentTypeId uint              `json:"payment_type_id"`
	RecordTime    uint              `json:"record_time"`  //订单时间
	OrderId       string            `json:"order_id"`     //订单ID
	OrderInfo     *entity.OrderInfo `json:"order_info"`   //订单详细
	OrderBase     *entity.OrderBase `json:"order_base"`   //订单基础信息
	TradeType     uint              `json:"trade_type"`   //交易类型
	StoreId       uint              `json:"store_id"`     //门店ID
	Store         *StoreBaseVo      `json:"store"`        // 采购商门店
	Amount        float64           `json:"amount"`       // 金额
	RecordTitle   string            `json:"record_title"` // 交易名称
}

type SellerAccountListPCOutput = ml.Pagination[*SellerAccountListPCVo]

type SellerAccountDetailPCOutput = struct {
	StartAmount   float64                    `json:"start_amount"`   //期初金额
	EndAmount     float64                    `json:"end_amount"`     //期末金额
	IncomeAmount  float64                    `json:"income_amount"`  //本期收入金额（元）
	ExpenseAmount float64                    `json:"expense_amount"` //本期支出金额（元）
	AccountType   uint                       `json:"account_type"`   //资金账号
	Items         []*SellerAccountDetailPCVo `json:"items"`          //入账类型列表（收入、支出类型聚类）
}

type SellerStatementRecordPCListOutput = struct {
	StartAmount   float64 `json:"start_amount"`   // 期初金额
	EndAmount     float64 `json:"end_amount"`     // 期末金额
	IncomeAmount  float64 `json:"income_amount"`  // 本期收入金额（元）
	ExpenseAmount float64 `json:"expense_amount"` // 本期支出金额（元）

	Items   []*SellerStatementRecordPCVo `json:"items"`   // 记录明细
	Page    int                          `json:"page"`    // 分页号码
	Total   int                          `json:"total"`   // 总页数
	Records int                          `json:"records"` // 数据总数
	Size    int                          `json:"size"`    // 单页数量
}

type SellerAccountRecordPCListOutput = struct {
	Items   []*SellerStatementRecordPCVo `json:"items"`   // 记录明细
	Page    int                          `json:"page"`    // 分页号码
	Total   int                          `json:"total"`   // 总页数
	Records int                          `json:"records"` // 数据总数
	Size    int                          `json:"size"`    // 单页数量
}

type BuyerConsumeRecordListInput struct {
	StoreId    uint   `json:"store_id"`
	RecordType string `json:"record_type"`
	Search     string `json:"search"`
	//Scope            string `json:"scope"`
	//PaymentTypeId    uint `json:"payment_type_id"`
	//TradeTypeId      uint `json:"trade_type_id"`
	//PaymentChannelId uint `json:"payment_channel_id"`
	PaginationInput
}

type BuyerConsumeRecordVo struct {
	OrderId          string       `json:"order_id"`
	RecordTitle      string       `json:"record_title"`
	RecordDesc       string       `json:"record_desc"`
	StoreId          uint         `json:"store_id"`
	Amount           float64      `json:"amount"`
	TradeTypeId      uint         `json:"trade_type_id"`      //交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;
	PaymentChannelId uint         `json:"payment_channel_id"` //1403-微信支付; 1401-支付宝支付; 1404-白条支付; 1422-线下支付; 1406-余额支付; 1413-积分支付; 1418-银行app支付;
	PaymentTypeId    uint         `json:"payment_type_id"`    //支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	Store            *StoreBaseVo `json:"store"`
	RecordTime       *gtime.Time  `json:"record_time"`
	RecordTag        string       `json:"record_tag"  d:"其它" ` //给前端用户的转换字段
}

type BuyerConsumeRecordListOutput = ml.Pagination[*BuyerConsumeRecordVo]

type AggPayTutelageOutput struct {
	PrePayTn string `json:"pre_pay_tn"` // 预支付标识信息
}

type BankTransferPayOutput struct {
	ReceiveName      string  `json:"receive_name"`       // 收款人
	ReceiveAccountNo string  `json:"receive_account_no"` // 收款账号
	AccountName      string  `json:"account_name"`       // 收款方开户行
	AreaInfo         string  `json:"area_info"`          // 收款方开户行所在地区
	Amount           float64 `json:"amount"`             // 转账金额
	UniqueOrderNo    string  `json:"unique_order_no"`
	PayStatus        string  `json:"pay_status"`
	RemitRemarkCode  string  `json:"remit_remark_code"`
}

type YopRefundBalanceInput struct {
	StoreId uint
	UserId  uint
	Amount  float64
}

type YopRefundBalanceOutput struct {
}

type YopRefundOrderInput struct {
	StoreId uint
	CtcId   string
	CtrId   string
	OrderId string
	Amount  float64
}

type YopRefundOrderOutput struct {
	Result *yeepay.TradeRefundRes `json:"result"`
}

type YopAccountPayOrderInput struct {
	RequestNo           string
	OrderAmount         float64
	ReceiveType         string
	ReceiverAccountNo   string // 银行账户
	ReceiverAccountName string // 开户名
	BankAccountType     string // 账户类型
	ReceiverBankCode    string // 开户总行
	BranchBankCode      string // 开户支行
}

type YopAccountPayOrderOutput struct {
	RequestNo string `json:"requestNo"` // 商户请求号
	OrderNo   string `json:"orderNo"`   // 易宝支付系统生成的付款订单号
	Status    string `json:"status"`
}

type StoreBankListInput struct {
	StoreId uint `json:"-"`
	ml.BaseList
	Where do.StoreBankCard
}

type StoreBankListOutput = ml.Pagination[*entity.StoreBankCard]

type StoreBankCreateInput struct {
	StoreId        uint    `json:"store_id"`
	UserId         uint    `json:"user_id"`
	CardNo         string  `json:"card_no"`
	CardName       string  `json:"card_name"`
	BankName       string  `json:"bank_name" `
	CardCode       string  `json:"card_code" `
	InitialBalance float64 `json:"initial_balance"`
}

type StoreBankCreateOutput struct {
	BankId int64 `json:"bank_id"`
}

type StoreBankEditInput struct {
	StoreId uint  `json:"-"`
	BankId  int64 `json:"bank_id"`
	Enable  bool  `json:"enable"` // 目前只支持修改这个状态
}

type StoreBankRemoveInput struct {
	BankId  int64 `json:"bank_id"`
	StoreId uint  `json:"-"`
}

type StoreBankInitOnlineInput struct {
	UserId   uint `json:"-"`
	StoreId  uint `json:"-"`
	CardCode string
	CardName string
}

type StoreBankInitOfflineInput struct {
	UserId  uint `json:"-"`
	StoreId uint `json:"-"`
}

type StoreBankInitOfflineBalanceInput struct {
	UserId  uint `json:"-"`
	StoreId uint `json:"-"`
}

type YopMerchant struct {
	// -----------------------------------------------------------------------------------------------------------------
	// 商户主体信息
	// -----------------------------------------------------------------------------------------------------------------
	BusinessRole string `json:"business_role" d:"SHARE_MERCHANT" v:"required|in:SETTLED_MERCHANT,SHARE_MERCHANT#请输入商户签约类型"` // 商户签约类型
	//signType	商户签约类型	String	是	32	INDIVIDUAL(个体工商户)：一般为个体户、个体工商户、个体经营。ENTERPRISE(企业)：一般为有限公司、有限责任公司。INSTITUTION(事业单位)：包括国内各级、各类政府机构、事业单位等（如：公安、党 团、司法、交通、旅游、工商税务、市政、医疗、教育、学校等机构）。COMMUNITY(社会团体)。
	SignType string `json:"sign_type" v:"required|in:INDIVIDUAL,ENTERPRISE,INSTITUTION,COMMUNITY#请输入商户签约类型"` // 商户签约类型
	//licenceNo	商户证件编号	String	是	64	统一社会信用代码证编号、事业单位法人证书编号、社会团体证书编号等，与商户签约类型匹配。
	LicenceNo string `json:"licence_no" v:"required|max-length:64"`
	//licenceUrl	商户证件照片	String	是	256	上传图片前需调用文件上传接口将文件上传至易宝服务器。（请提供证件副本）
	LicenceUrl string `json:"licence_url" v:"required|url|max-length:256"`
	//signName	商户签约名称	String	是	128	与商户证件主体名称一致。
	SignName string `json:"sign_name" v:"required|max-length:128"`
	//shortName	商户简称	String	是	128	将在收银台页面或者支付完成页向买家展示。
	ShortName string `json:"short_name" v:"required|max-length:128"`
	//openAccountLicenceUrl	开户许可证照片	String	是	256	为增加商户入网审核通过率，请上传开户许可证，上传图片前需调用文件上传接口将文件上传至易宝服务器。
	//如果无法提供开户许可证，还可提供基本存款账户信息、印鉴卡、结算账户开户回执单、银行电子回单、企业网银登录截图。
	//当商户类型为个体工商户时，还可以上传结算银行卡照片。
	OpenAccountLicenceUrl string `json:"open_account_licence_url" v:"required|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 商户法人信息
	// -----------------------------------------------------------------------------------------------------------------
	//legalName	法人姓名	String	是	128	请填写法人对应身份证件的姓名。
	LegalName string `json:"legal_name" v:"required|max-length:128"`
	//legalLicenceType	法人证件类型	String	否	32	ID_CARD(法人身份证)FPRP(外国人永久居留身份证)PASSPORT(护照)HM_VISITORPASS(港澳居民往来内地通行证)TAIWAN(台胞证)SOLDIER(士兵证)OFFICERS(军官证)不填默认法人身份证ID_CARD
	LegalLicenceType string `json:"legal_licence_type" v:"in:ID_CARD"`
	//legalLicenceNo	法人证件号码	String	是	256	请填写法人对应身份证件号码。
	LegalLicenceNo string `json:"legal_licence_no" v:"required|max-length:256"`
	//legalLicenceFrontUrl	法人证件人像面照片	String	是	256	请上传带有人像面的法人证件照片。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceFrontUrl string `json:"legal_licence_front_url" v:"required|url|max-length:256"`
	//legalLicenceBackUrl	法人证件非人像面照片	String	是	256	如为身份证，请上传国徽面照片；如为港澳台通行证，请上传人像面反面照片；如为护照，再次上传人像面照片即可。上传图片前需调用文件上传接口将文件上传至易宝服务器。
	LegalLicenceBackUrl string `json:"legal_licence_back_url" v:"required|url|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 商户联系人信息
	// -----------------------------------------------------------------------------------------------------------------
	//contactName	商户联系人姓名	String	是	512	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	ContactName string `json:"contact_name" v:"required|max-length:512"`
	//contactLicenceNo	商户联系人证件号码	String	否	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。不传默认法人证件号。
	//ContactLicenceNo string `json:"contact_licence_no" v:"required|max-length:256"`
	//contactMobile	商户联系人手机号	String	是	256	用于商户与易宝之间的业务联系，请按照真实联系人信息填写。
	//可用于商户后台（登陆、接收初始账号密码等).
	ContactMobile string `json:"contact_mobile" v:"required|max-length:256"`
	//contactEmail	商户联系人邮箱	String	是	256	1.可用于商户使用的产品/服务升级维护通知发送。
	//2.可用于商户通道报备。
	//3.可用于接收协议文件。
	ContactEmail string `json:"contact_email" v:"required|max-length:256"`

	// -----------------------------------------------------------------------------------------------------------------
	// 结算账户信息
	// -----------------------------------------------------------------------------------------------------------------
	//bankAccountType	银行账户类型	String	是	32	企业：对公账户/单位结算卡个体户：对公账户/借记卡/存折UNIT_SETTLEMENT_CARD(单位结算卡)ENTERPRISE_ACCOUNT(对公账户)DEBIT_CARD(借记卡)PASSBOOK(存折)
	BankAccountType string `json:"bank_account_type" v:"required|in:UNIT_SETTLEMENT_CARD,ENTERPRISE_ACCOUNT,DEBIT_CARD,PASSBOOK"`
	// 账户名称
	//BankAccountName string `json:"bank_account_name" v:"required|max-length:64"`
	//bankCardNo	银行账户号码	String	是	256
	BankCardNo string `json:"bank_card_no" v:"required|max-length:256"`
	//bankCode	银行账户开户总行编码	String	否	64	总行编码和联行号二选一必填，编码请参考易宝支付总行编码。
	BankCode string `json:"bank_code" v:"required|max-length:64"`
	// 支行
	BankBranchCode string `json:"bank_branch_code" v:"max-length:64"`

	// -----------------------------------------------------------------------------------------------------------------
	// 补充地址信息
	// -----------------------------------------------------------------------------------------------------------------
	ProvinceId int64  `json:"province_id"` // 省份
	Province   string `json:"province"`    // 省份
	CityId     int64  `json:"city_id"`     // 市
	City       string `json:"city"`        // 市
	CountyId   int64  `json:"county_id"`   // 县区
	County     string `json:"county"`      // 县区
	Address    string `json:"address"`     // 店铺详细地址
}

type YopListMerchantInput struct {
	ml.BaseList
	Where do.YeepayMerchant
}

type YopListMerchantOutput = ml.Pagination[*YopMerchantVo]

type YopMerchantVo struct {
	*entity.YeepayMerchant
	Merchant *YopMerchant `json:"merchant" gorm:"-"`
}

type YopCreateMerchantInput struct {
	StoreId  uint         `json:"store_id"` // 供应商编号
	UserId   uint         `json:"user_id" d:"0"`
	Merchant *YopMerchant `json:"merchant" gorm:"-"`
}

type YopEditMerchantInput struct {
	MerId    int64        `json:"mer_id"`
	Merchant *YopMerchant `json:"merchant" gorm:"-"`
}

type YopDetailMerchantInput struct {
	MerId   int64 `json:"mer_id"`
	StoreId uint  `json:"store_id"`
}

type YopDetailMerchantOutput = YopMerchantVo

type YopSubmitAuditMerchantInput struct {
	MerId   int64 `json:"mer_id"`
	StoreId uint  `json:"store_id"`
}

type YopFetchStatusMerchantInput struct {
	MerId   int64 `json:"mer_id"`
	StoreId uint  `json:"store_id"`
}

type YopRegisterNotifyInput struct {
	*yeepay.RegisterResultNotify
	Content []byte
}

type ConsumeTradeListInput struct {
	ml.BaseList
	Where do.ConsumeTrade // 查询条件
}

type ConsumeTradeListOutput = ml.Pagination[*entity.ConsumeTrade]

type ConsumeDepositInput struct {
	DepositNo            string      `json:"deposit_no"                  `                                   // 商城支付编号
	DepositTradeNo       string      `json:"deposit_trade_no"            `                                   // 交易号:支付宝etc
	DepositOtherTradeNo  string      `json:"deposit_other_trade_no"      orm:"deposit_other_trade_no"      ` // 其他支付号：易宝订单号
	OrderId              string      `json:"order_id"                    `                                   // 商户网站唯一订单号(DOT):合并支付则为多个订单号, 没有创建联合支付交易号
	PaymentChannelId     uint        `json:"payment_channel_id"          `                                   // 支付渠道
	DepositSubject       string      `json:"deposit_subject"             `                                   // 商品名称
	DepositPaymentType   uint        `json:"deposit_payment_type"        `                                   // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	DepositTradeStatus   string      `json:"deposit_trade_status"        `                                   // 交易状态
	DepositBuyerId       string      `json:"deposit_buyer_id"            `                                   // 买家支付用户号
	DepositTotalFee      float64     `json:"deposit_total_fee"           `                                   // 交易金额
	DepositPrice         float64     `json:"deposit_price"               `                                   // 商品单价
	DepositNotifyTime    *gtime.Time `json:"deposit_notify_time"         `                                   // 通知时间
	DepositNotifyType    string      `json:"deposit_notify_type"         `                                   // 通知类型
	DepositNotifyContext string      `json:"deposit_notify_context"      orm:"deposit_notify_context"      ` // 通知内容-解密后的
	DepositService       string      `json:"deposit_service"             orm:"deposit_service"             ` // 交易类型 扫码支付等
	DepositTime          int64       `json:"deposit_time"                `                                   // 支付时间
	DepositState         uint        `json:"deposit_state"               `                                   // 支付状态:0-默认; 1-接收正确数据处理完逻辑; 9-异常订单
	DepositReview        bool        `json:"deposit_review"              `                                   // 收款确认(BOOL):0-未确认;1-已确认
	IsWechatB2BPay       bool        `json:"-" orm:"-"`                                                      // 是否是微信企业付款
}

type ConsumeWithdrawListInput struct {
	ml.BaseList
	Where do.ConsumeWithdraw
}

type ConsumeWithdrawListOutput = ml.Pagination[*entity.ConsumeWithdraw]

type ConsumeWithdrawCreateInput struct {
	StoreId       uint    `json:"store_id"`
	UserId        uint    `json:"user_id"`
	RequestAmount float64 `json:"request_amount"`
	Remark        string  `json:"remark"`
	FundAccountId int64   `json:"fund_account_id"`
	CardType      string  `json:"card_type"`
}

type ConsumeWithdrawCreateOutput struct {
	WithdrawId int64 `json:"withdraw_id"`
}

type ConsumeWithdrawAuditInput struct {
	UserId         uint  `json:"user_id"`
	WithdrawId     int64 `json:"withdraw_id"`
	ReceiveType    string
	State          int
	OperatorRemark string
}

type ConsumeWithdrawAuditOutput struct {
	WithdrawId int64 `json:"withdraw_id"`
}

type ConsumeWithdrawResultNotifyInput struct {
	NotifyContent []byte // 通知内容
	Notify        *yeepay.AccountPayOrderNotify
}
