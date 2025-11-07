// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreInfoDao is the data access object for table shop_store_info.
type StoreInfoDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns StoreInfoColumns // columns contains all the column names of Table for convenient usage.
}

// StoreInfoColumns defines and stores column names for table shop_store_info.
type StoreInfoColumns struct {
	StoreId                string // 店铺编号
	StoreNumber            string // 客户编码
	StoreBanner            string // 店铺banner
	StoreTel               string // 卖家电话
	StoreFreeShipping      string // 免运费额度
	StoreTemplate          string // 店铺绑定模板
	StoreStateId           string // 店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
	StorePaymentState      string // 付款状态(ENUM):0-未付款;   1-已付款待审核;   2-审核通过
	StoreStartTime         string // 本次开始时间
	StoreEndTime           string // 有效期截止时间
	StoreCloseReason       string // 关闭原因
	StoreNotice            string // 购买须知
	Follower               string // 跟进人
	WxChat                 string // 微信
	StoreProvinceId        string // 省份
	StoreProvince          string // 省份
	StoreCityId            string // 市
	StoreCity              string // 市
	StoreCountyId          string // 县区
	StoreCounty            string // 县区
	StoreAddress           string // 店铺详细地址
	CompanyContacter       string // 联系人
	CompanyPhone           string // 店铺电话
	CompanyIntl            string // 电话国家码
	CompanyLegalPerson     string // 公司法人
	CompanyIdcard          string // 公司法人省份证
	CompanyDoorheadPhoto   string // 门头照
	CompanyBusinessLicense string // 营业执照
	CompanyNature          string // 公司性质:1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType            string // 供应商公司类型: 10 企业商户;20 小微商户
	CompanyExpInfo         string // 扩展信息
	CreatedAt              string //
	UpdatedAt              string //
	IsEnableAudit          string // 是否开启审核功能
	StoreCertId            string // 店铺资料认证状态(ENUM): 3210-未认证;   3220-认证中 ;  3230-已认证
	AuditRemark            string // 审核备注
	CreatorStoreId         string // 注册者实体ID（自主注册-回填store_id; 代注册-回填代注册者store_id; 颖链后台注册-回填0）
	CertifierStoreId       string // 认证者实体ID（第三方认证-回填代认证者store_id; 颖链后台认证-回填0）
	OwnerUserId            string // 店铺/门店/公司的所属者Owner，唯一主账号的user_id
	VisibleScope           string // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享
	OtherContacter         string // 其他联系人
}

// storeInfoColumns holds the columns for table shop_store_info.
var storeInfoColumns = StoreInfoColumns{
	StoreId:                "store_id",
	StoreNumber:            "store_number",
	StoreBanner:            "store_banner",
	StoreTel:               "store_tel",
	StoreFreeShipping:      "store_free_shipping",
	StoreTemplate:          "store_template",
	StoreStateId:           "store_state_id",
	StorePaymentState:      "store_payment_state",
	StoreStartTime:         "store_start_time",
	StoreEndTime:           "store_end_time",
	StoreCloseReason:       "store_close_reason",
	StoreNotice:            "store_notice",
	Follower:               "follower",
	WxChat:                 "wx_chat",
	StoreProvinceId:        "store_province_id",
	StoreProvince:          "store_province",
	StoreCityId:            "store_city_id",
	StoreCity:              "store_city",
	StoreCountyId:          "store_county_id",
	StoreCounty:            "store_county",
	StoreAddress:           "store_address",
	CompanyContacter:       "company_contacter",
	CompanyPhone:           "company_phone",
	CompanyIntl:            "company_intl",
	CompanyLegalPerson:     "company_legal_person",
	CompanyIdcard:          "company_idcard",
	CompanyDoorheadPhoto:   "company_doorhead_photo",
	CompanyBusinessLicense: "company_business_license",
	CompanyNature:          "company_nature",
	CompanyType:            "company_type",
	CompanyExpInfo:         "company_exp_info",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
	IsEnableAudit:          "is_enable_audit",
	StoreCertId:            "store_cert_id",
	AuditRemark:            "audit_remark",
	CreatorStoreId:         "creator_store_id",
	CertifierStoreId:       "certifier_store_id",
	OwnerUserId:            "owner_user_id",
	VisibleScope:           "visible_scope",
	OtherContacter:         "other_contacter",
}

// NewStoreInfoDao creates and returns a new DAO object for table data access.
func NewStoreInfoDao() *StoreInfoDao {
	return &StoreInfoDao{
		group:   "shop",
		table:   "shop_store_info",
		columns: storeInfoColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreInfoDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreInfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreInfoDao) Columns() StoreInfoColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreInfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreInfoDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
