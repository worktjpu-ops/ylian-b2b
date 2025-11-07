package model

import (
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 采购商用户信息
// ---------------------------------------------------------------------------------------------------------------------

type MyInfoVo struct {
	entity.UserInfo
	StoreState    StoreStateEnum        `json:"store_state_id"    ` // 店铺状态
	StoreCert     StoreCertEnum         `json:"store_cert_id"    `  // 店铺状态
	IsEnableAudit bool                  `json:"is_enable_audit"`    // 是否开启审核功能
	VisibleScope  VisibleScopeEnum      `json:"visible_scope"`      // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享
	StoreBase     *entity.StoreBase     `json:"store"    `          // 当前店铺
	Role          []*entity.StoreRole   `json:"role"     `          // 角色
	AllStoreBase  []*entity.StoreBase   `json:"all_store"    `      // 店铺列表
	AllRole       []*entity.StoreRole   `json:"all_role"     `      // 角色
	Employee      *entity.StoreEmployee `json:"employee" `          // 员工数量
	Bind          StatEmployeeBind      `json:"bind"     `
	OpenId        string                `json:"open_id"`
	IsBindWechat  bool                  `json:"is_bind_wechat"` // 是否绑定微信小程序
	Env           string                `json:"env"`
}
type BuyerMyStatVo struct {
	FavSellerNum     int `json:"fav_seller_num"    ` // 收藏供应商家数量
	FavBuyerNum      int `json:"fav_buyer_num"     ` // 收藏采购商家数量
	FavSpuNum        int `json:"fav_spu_num"     `   // 收藏商品Spu数量
	ProductBrowseNum int `json:"product_browse_num"` // 浏览记录

	UserMoney      float64 `json:"userMoney"        ` // 用户资金
	AccountPayable float64 `json:"account_payable"  ` // 应付账款
	BankCardNum    int     `json:"bank_card_num"    ` // 银行卡

	WaitPayOrderNum      int `json:"wait_pay_order_num" `      // 待付款订单
	WaitShippingOrderNum int `json:"wait_shipping_order_num" ` // 待发货订单
	WaitReceiveOrderNum  int `json:"wait_receive_order_num" `  // 待收货订单
}

// ---------------------------------------------------------------------------------------------------------------------
// 供应商用户信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyStatVo struct {
	IncomeAmount         float64 `json:"income_amount"`          // 收益金额
	Balance              float64 `json:"balance"`                // 可用余额
	FrozenBalance        float64 `json:"frozen_balance"`         // 不可用余额
	WaitSettlementAmount float64 `json:"wait_settlement_amount"` // 待结算金额
	AccountsReceivable   float64 `json:"accounts_receivable"`    // 待收赊账款
}

// ---------------------------------------------------------------------------------------------------------------------
// 添加员工
// ---------------------------------------------------------------------------------------------------------------------

type EmployeeAddInput struct {
	UserId       uint         `json:"user_id"         ` // 用户编号
	UserType     UserTypeEnum `json:"user_type"`
	UserName     string       `json:"username" `
	Phone        string       `json:"phone"    `
	CountryCode  string       `json:"country_code"`
	EmployeeNo   string       `json:"employee_no"`
	StoreId      uint         `json:"store_id" `
	StoreGroupId int64        `json:"store_group_id"`

	BindSelfRoleKey []string `json:"bind_self_role_key"  ` // 绑定自身角色
	BindRoleKey     []string `json:"bind_role_key"  `      // 绑定下级店铺角色
	BindStoreId     []uint   `json:"bind_store_id" `       // 绑定下级店铺

	BindStore   []*EmployeeBind // 绑定下级店铺
	BindCompany []*EmployeeBind // 绑定自身
}

type EmployeeBind struct {
	UserId      uint     `json:"user_id"         ` // 用户编号
	BindRoleKey []string `json:"bind_role_key"  `
	BindStoreId uint     `json:"bind_store_id" `
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工
// ---------------------------------------------------------------------------------------------------------------------

type EmployeeEditInput struct {
	EmployeeId int64 `json:"employee_id"` // 员工编号
	EmployeeAddInput
}

// ---------------------------------------------------------------------------------------------------------------------
// 员工列表
// ---------------------------------------------------------------------------------------------------------------------

type EmployeeDetailVo struct {
	entity.StoreEmployee
	User      *entity.UserInfo    `json:"user" `
	BindRole  []*entity.StoreRole `json:"bind_role"  `
	BindStore []*entity.StoreBase `json:"bind_store" `
}

type MyEmployeeListInput struct {
	ml.BaseList
	TimeRange

	Search  string `json:"search"  `
	StoreId uint   `json:"store_id"                  ` // 店铺编号
}
type EmployeeVo struct {
	entity.StoreEmployee
	User  *entity.UserInfo    `json:"user" `
	Bind  StatEmployeeBind    `json:"bind"`
	Roles []*entity.StoreRole `json:"roles"`
}

type StatEmployeeBind struct {
	UserId       int64 `json:"user_id"       ` // 员工编号
	BindStoreNum int   `json:"bind_store_num"`
	BindRoleNum  int   `json:"bind_role_num"`
}
type MyEmployeeListOutput ml.Pagination[*EmployeeVo]

// ---------------------------------------------------------------------------------------------------------------------
// 权限：资源类型，操作类型
// ---------------------------------------------------------------------------------------------------------------------

type AuthPerm struct {
	Res AuthResEnum
	Act []AuthActEnum
}

// ---------------------------------------------------------------------------------------------------------------------
//
// ---------------------------------------------------------------------------------------------------------------------

type UserInfoOutput struct {
	entity.UserInfo
	UserIdcardImageList []string `json:"user_idcard_image_list"               ` // 身份证图片(DOT)

	CurrencyId             uint    `json:"currency_id"               ` // 货币编号
	CurrencySymbolLeft     string  `json:"currency_symbol_left"      ` // 左符号
	UserMoney              float64 `json:"user_money"                ` // 用户资金
	UserMoneyFrozen        float64 `json:"user_money_frozen"         ` // 冻结资金:待结算余额
	UserRechargeCard       float64 `json:"user_recharge_card"        ` // 充值卡余额
	UserRechargeCardFrozen float64 `json:"user_recharge_card_frozen" ` // 冻结充值卡:待结算
	UserPoints             float64 `json:"user_points"               ` // 积分
	UserPointsFrozen       float64 `json:"user_points_frozen"        ` // 冻结积分
	UserCredit             float64 `json:"user_credit"               ` // 可用信用
	UserCreditFrozen       float64 `json:"user_credit_frozen"        ` // 冻结额度
	UserCreditUsed         float64 `json:"user_credit_used"          ` // 使用信用
	UserCreditTotal        float64 `json:"user_credit_total"         ` // 信用额度
	UserMargin             float64 `json:"user_margin"               ` // 保证金
	UserRedpack            float64 `json:"user_redpack"              ` // 红包额度
	UserRedpackFrozen      float64 `json:"user_redpack_frozen"       ` // 红包冻结额度

	Permissions []string `json:"permissions"    ` // 权限列表
	RoleName    string   `json:"role_name"    `   // 角色列表
	RoleId      uint     `json:"role_id"    `     // 角色编号:0-用户;2-商家;3-门店;9-平台;

	SiteId   uint `json:"site_id"    `   // 分站编号:0-总站
	StoreId  uint `json:"store_id"    `  // 店铺编号
	ChainId  uint `json:"chain_id"    `  // 门店编号
	ClientId uint `json:"client_id"    ` // 后台管理:admin=1;移动端front=0

	//其它信息
	UdAddress          string      `json:"ud_address"              ` //详细地址
	UserLevelName      string      `json:"user_level_name"         ` //等级名称
	UserRegTime        interface{} `json:"user_reg_time"           ` //注册时间
	UserLoginTime      interface{} `json:"user_login_time"         ` //登录时间
	TagTitles          string      `json:"tag_titles"              ` //标签标题(DOT)
	TagTitleList       []string    `json:"tag_title_list"          ` //标签标题(DOT)
	TagGroupNames      string      `json:"tag_group_names"         ` //分组名称(DOT)
	TagIds             string      `json:"tag_ids"                 ` //用户标签(DOT)
	MonthOrder         interface{} `json:"month_order"             ` //本月订单
	TotalOrder         interface{} `json:"total_order"             ` //总计订单
	MonthTrade         interface{} `json:"month_trade"             ` //本月消费金额
	TotalTrade         interface{} `json:"total_trade"             ` //总消费金额
	Voucher            int64       `json:"voucher"                 ` //优惠券数量
	WaitPayNum         int64       `json:"wait_pay_num"            ` //待付款数量
	FavoritesGoodsNum  int64       `json:"favorites_goods_num"     ` //收藏数量
	ConcernNum         int64       `json:"concern_num"             ` //关注数量
	UnreadNumber       int         `json:"unread_number"           ` //未读消息数量
	CommissionAmount   float64     `json:"commission_amount"       ` //佣金总额:历史总额度
	UserCommissionNow  float64     `json:"user_commission_now"     ` //累计佣金
	MonthCommissionBuy float64     `json:"month_commission_buy"    ` //本月预估收益
	UserParentId       interface{} `json:"user_parent_id"          ` //上级用户编号
}

// UserVoucherRes 优惠券列表结构体
type UserVoucherRes struct {
	entity.UserVoucher
	Id               uint           `json:"id"`
	StoreName        string         `json:"store_name"`
	ActivityRuleJson ActivityRuleVo `json:"activity_rule_json"`
	ItemIds          []string       `json:"item_ids"`
	ActivityState    uint           `json:"activity_state"`
	VoucherEffect    bool           `json:"voucher_effect"`
}

type UserVoucherListOutput struct {
	Items []*UserVoucherRes

	Page    int // 分页号码
	Total   int // 总页数
	Records int // 数据总数
	Size    int // 单页数量
}

// UserRoleCompanyListInput 用户角色绑定关系
type UserRoleCompanyListInput struct {
	ml.BaseList
	Where do.UserRoleCompany // 查询条件
}

type UserBindConnectListOutput struct {
	Items   []*entity.UserRoleCompany // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

type UserRoleCompanyListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 用户信息列表
// ---------------------------------------------------------------------------------------------------------------------

type UserInfoListInput struct {
	ml.BaseList
	TimeRange

	Search   string       `json:"search"`
	UserType UserTypeEnum `json:"user_type"  ` //用户类型
	UserId   uint         `json:"user_id"`
}
type UserInfoListVo struct {
	entity.UserInfo
	Roles     []*entity.StoreRole `json:"roles"`
	StoreBase *StoreBaseVo        `json:"store_base"`
}
type UserInfoListOutput ml.Pagination[*UserInfoListVo]

type UserWechatBindInput struct {
	UserId   uint   `json:"user_id"`
	UserType string `json:"user_type"`
	Code     string `json:"code"`
}

type UserWechatUnbindInput struct {
	UserId   uint   `json:"user_id"`
	UserType string `json:"user_type"`
	OpenId   string `json:"openid"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 员工分配资源
// ---------------------------------------------------------------------------------------------------------------------

type AddEmployeeScopeInput struct {
	UserId        uint   `json:"user_id"   v:"required#请输入用户ID"`
	BuyerStoreIds []uint `json:"buyer_store_ids"` // 买家店铺编号

	StoreId uint `json:"-"` // 店铺编号
}
type EmployeeScope struct {
	BuyerStoreIds []int64 `json:"buyer_store_ids"` // 买家店铺编号
}
