package model

import (
	"yinglianai.com/internal/model/entity"
)

// ImConfigVo IM配置
type ImConfigVo struct {
	Puid     int  `json:"puid,omitempty"`       // IM平台编号
	ImUserId uint `json:"im_user_id,omitempty"` // 用户编号
	ImEnable bool `json:"im_enable,omitempty"`  // 是否启用IM
}

// PagePopUpVo 页面弹窗
type PagePopUpVo struct {
	PopUpEnable bool   `json:"pop_up_enable,omitempty"` // 是否展示弹窗图片
	PopUpImage  string `json:"pop_up_image,omitempty"`  // 弹窗图片
	PopUpUrl    string `json:"pop_up_url,omitempty"`    // 弹窗网址
}

type PageDetail struct {
	entity.PageBase                // 继承自PageBase
	Im              *ImConfigVo    `json:"im,omitempty"`          // IM配置
	PageLoaded      bool           `json:"page_loaded,omitempty"` // 页面是否加载完毕
	PopUps          []*PagePopUpVo `json:"pop_ups,omitempty"`     // 弹窗集合
}

// PageDataItemVo 页面数据项VO
type PageDataItemVo struct {
	Id            uint64  `json:"id"`             // 主键
	Path          string  `json:"path"`           // 图片地址
	PathBg        string  `json:"pathBg"`         // 图片地址 fix for swipe
	Name          string  `json:"name"`           // 标题
	MarketPrice   float64 `json:"market_price"`   // 市场价
	ItemSalePrice float64 `json:"ItemSalePrice"`  // 销售价
	ProductTips   string  `json:"ProductTips"`    // 广告语
	AppUrl        string  `json:"AppUrl"`         // 访问网址
	AppId         string  `json:"AppId"`          // 小程序AppId
	MinAppUrl     string  `json:"MinAppUrl"`      // 小程序跳转的页面
	StartTime     string  `json:"start_time"`     // 开始时间
	StartTimeStr  string  `json:"start_time_str"` // 开始时间
	EndTime       string  `json:"end_time"`       // 结束时间
	EndTimeStr    string  `json:"end_time_str"`   // 结束时间
	UserLimit     uint    `json:"UserLimit"`      // {{items.UserLimit}}人团
	OrderCount    uint    `json:"OrderCount"`     // 已有{{items.OrderCount}}人参加
	FlexNum       uint    `json:"flexNum"`        // 表格宽度
	SelectType    uint    `json:"selectType"`     // selectType
	Did           uint64  `json:"did"`            // 主键
	SpecImg       string  `json:"specImg"`        // 图片规格
	KeyWord       string  `json:"keyWord"`        // 搜索关键字
	Words         string  `json:"words"`          // 富文本
}
type PageCategoryNavVo struct {
	entity.PageCategoryNav             // 继承自PageCategoryNav
	ProductCategoryTree    interface{} `json:"product_category_tree" ` // 分类树
	ProductItems           interface{} `json:"product_items" `         // 商品列表
}

// ---------------------------------------------------------------------------------------------------------------------
// OCR
// ---------------------------------------------------------------------------------------------------------------------

type OcrInput struct {
	Url string `json:"url"       ` // 图片地址
}

// OcrIdCardOutput 身份证
type OcrIdCardOutput struct {
	//  "address": "上海市西藏南路-瞿溪路弘辉名苑",
	//               "birthDate": "2006年10月2日",
	//               "ethnicity": "汉",
	//               "idNumber": "371002200610020000",
	//               "name": "方大呆",
	//               "sex": "女"

	Address   string `json:"address"`
	BirthDate string `json:"birth_date" `
	Ethnicity string `json:"ethnicity"`
	IdNumber  string `json:"id_number"`
	Name      string `json:"name"`
	Sex       string `json:"sex"`
}

// OcrBusinessLicenseOutput 营业执照
type OcrBusinessLicenseOutput struct {
	// "RegistrationDate":"2024年06月21日"
	//"companyType":"有限责任公司"
	//"companyName":"深圳颖链智能科技有限公司"
	//"businessScope":""
	//"title":"营业执照"
	//"validPeriod":""
	//"companyForm":""
	//"creditCode":"91440300MADMXXY4XJ"
	//"registeredCapital":""
	//"legalPerson":"郑磊"
	//"validFromDate":"20240621"
	//"businessAddress":"深圳市南山区桃源街道平山社区丽山路10号大学城创业园1102"
	//"issueDate":"2024年10月18日"
	//"validToDate":""

	RegistrationDate string `json:"registration_date"`
	CompanyType      string `json:"company_type"`
	CompanyName      string `json:"company_name"`
	CreditCode       string `json:"credit_code"`
	LegalPerson      string `json:"legal_person"`
	BusinessAddress  string `json:"business_address"`

	Address *entity.OrderLogisticsAddress `json:"address"`
}

// OcrBankCardOutput 银行卡
type OcrBankCardOutput struct {
	//"cardType":"DC"
	//"bankName":"交通银行"
	//"cardNumber":"6222621370000000000"
	//"validToDate":"2024/12"

	CardType    string `json:"card_type"`
	BankName    string `json:"bank_name"`
	CardNumber  string `json:"card_number"`
	ValidToDate string `json:"valid_to_date"`
}

// OcrBankAccountPermitOutput 银行账户信息
type OcrBankAccountPermitOutput struct {
	//bankAccount:944032013000007924
	//legalRepresentative:陶秋芬
	//permitNumber:
	//approvalNumber:J5840338245201
	//title:基本存款账户信息
	//depositaryBank:中国邮政储蓄银行股份有限公司深圳深圳湾支行
	//customerName:深圳市麟禾贸易有限公司
	//isCopy:否

	BankAccount         string `json:"bank_account"`
	LegalRepresentative string `json:"legal_representative"`
	PermitNumber        string `json:"permit_number"`
	ApprovalNumber      string `json:"approval_number"`
	Title               string `json:"title"`
	DepositaryBank      string `json:"depositary_bank"`
	CustomerName        string `json:"customer_name"`

	YeepayBank *entity.YeepayBank `json:"yeepay_bank"`
}
