package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreInfo is the golang structure for table store_info.
type StoreInfo struct {
	StoreId                uint        `json:"store_id"                 orm:"store_id"                 `       // 店铺编号
	StoreNumber            string      `json:"store_number"             orm:"store_number"             `       // 客户编码
	StoreBanner            string      `json:"store_banner"             orm:"store_banner"             `       // 店铺banner
	StoreTel               string      `json:"store_tel"                orm:"store_tel"                `       // 卖家电话
	StoreFreeShipping      int64       `json:"store_free_shipping"      orm:"store_free_shipping"      `       // 免运费额度
	StoreTemplate          string      `json:"store_template"           orm:"store_template"           `       // 店铺绑定模板
	StoreStateId           int         `json:"store_state_id"           orm:"store_state_id"           `       // 店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
	StorePaymentState      int         `json:"store_payment_state"      orm:"store_payment_state"      `       // 付款状态(ENUM):0-未付款;   1-已付款待审核;   2-审核通过
	StoreStartTime         *gtime.Time `json:"store_start_time"         orm:"store_start_time"         `       // 本次开始时间
	StoreEndTime           *gtime.Time `json:"store_end_time"           orm:"store_end_time"           `       // 有效期截止时间
	StoreCloseReason       string      `json:"store_close_reason"       orm:"store_close_reason"       `       // 关闭原因
	StoreNotice            string      `json:"store_notice"             orm:"store_notice"             `       // 购买须知
	Follower               string      `json:"follower"                 orm:"follower"                 `       // 跟进人
	WxChat                 string      `json:"wx_chat"                  orm:"wx_chat"                  `       // 微信
	StoreProvinceId        int64       `json:"store_province_id"        orm:"store_province_id"        `       // 省份
	StoreProvince          string      `json:"store_province"           orm:"store_province"           `       // 省份
	StoreCityId            int64       `json:"store_city_id"            orm:"store_city_id"            `       // 市
	StoreCity              string      `json:"store_city"               orm:"store_city"               `       // 市
	StoreCountyId          int64       `json:"store_county_id"          orm:"store_county_id"          `       // 县区
	StoreCounty            string      `json:"store_county"             orm:"store_county"             `       // 县区
	StoreAddress           string      `json:"store_address"            orm:"store_address"            `       // 店铺详细地址
	CompanyContacter       string      `json:"company_contacter"        orm:"company_contacter"        `       // 联系人
	CompanyPhone           string      `json:"company_phone"            orm:"company_phone"            `       // 店铺电话
	CompanyIntl            string      `json:"company_intl"             orm:"company_intl"             `       // 电话国家码
	CompanyLegalPerson     string      `json:"company_legal_person"     orm:"company_legal_person"     `       // 公司法人
	CompanyIdcard          string      `json:"company_idcard"           orm:"company_idcard"           `       // 公司法人省份证
	CompanyDoorheadPhoto   string      `json:"company_doorhead_photo"   orm:"company_doorhead_photo"   `       // 门头照
	CompanyBusinessLicense string      `json:"company_business_license" orm:"company_business_license" `       // 营业执照
	CompanyNature          string      `json:"company_nature"           orm:"company_nature"           `       // 公司性质:1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType            string      `json:"company_type"             orm:"company_type"             `       // 供应商公司类型: 10 企业商户;20 小微商户
	CompanyExpInfo         string      `json:"company_exp_info"         orm:"company_exp_info"         `       // 扩展信息
	CreatedAt              *gtime.Time `json:"created_at"               orm:"created_at"               `       //
	UpdatedAt              *gtime.Time `json:"updated_at"               orm:"updated_at"               `       //
	IsEnableAudit          bool        `json:"is_enable_audit"          orm:"is_enable_audit"          `       // 是否开启审核功能
	StoreCertId            int         `json:"store_cert_id"            orm:"store_cert_id"            `       // 店铺资料认证状态(ENUM): 3210-未认证;   3220-认证中 ;  3230-已认证
	AuditRemark            string      `json:"audit_remark"             orm:"audit_remark"             `       // 审核备注
	CreatorStoreId         uint        `json:"creator_store_id"         orm:"creator_store_id"             `   // 注册者实体ID （自主注册-回填store_id; 代注册-回填代注册者store_id; 颖链后台注册-回填0）
	CertifierStoreId       uint        `json:"certifier_store_id"       orm:"certifier_store_id"             ` // 认证者实体ID （第三方认证-回填代认证者store_id; 颖链后台认证-回填0）
	OwnerUserId            uint        `json:"owner_user_id"            orm:"owner_user_id"             `      // 店铺/门店/公司的所属者Owner，唯一主账号的user_id
	VisibleScope           string      `json:"visible_scope"            orm:"visible_scope"            `       // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享
	OtherContacter         string      `json:"other_contacter"          orm:"other_contacter"          `       // 其他联系人
}
