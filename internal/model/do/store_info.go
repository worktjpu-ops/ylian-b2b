package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreInfo is the golang structure of table shop_store_info for DAO operations like Where/Data.
type StoreInfo struct {
	g.Meta                 `orm:"table:shop_store_info, do:true"`
	StoreId                interface{} // 店铺编号
	StoreNumber            interface{} // 客户编码
	StoreBanner            interface{} // 店铺banner
	StoreTel               interface{} // 卖家电话
	StoreFreeShipping      interface{} // 免运费额度
	StoreTemplate          interface{} // 店铺绑定模板
	StoreStateId           interface{} // 店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
	StorePaymentState      interface{} // 付款状态(ENUM):0-未付款;   1-已付款待审核;   2-审核通过
	StoreStartTime         *gtime.Time // 本次开始时间
	StoreEndTime           *gtime.Time // 有效期截止时间
	StoreCloseReason       interface{} // 关闭原因
	StoreNotice            interface{} // 购买须知
	Follower               interface{} // 跟进人
	WxChat                 interface{} // 微信
	StoreProvinceId        interface{} // 省份
	StoreProvince          interface{} // 省份
	StoreCityId            interface{} // 市
	StoreCity              interface{} // 市
	StoreCountyId          interface{} // 县区
	StoreCounty            interface{} // 县区
	StoreAddress           interface{} // 店铺详细地址
	CompanyContacter       interface{} // 联系人
	CompanyPhone           interface{} // 店铺电话
	CompanyIntl            interface{} // 电话国家码
	CompanyLegalPerson     interface{} // 公司法人
	CompanyIdcard          interface{} // 公司法人省份证
	CompanyDoorheadPhoto   interface{} // 门头照
	CompanyBusinessLicense interface{} // 营业执照
	CompanyNature          interface{} // 公司性质:1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType            interface{} // 供应商公司类型: 10 企业商户;20 小微商户
	CompanyExpInfo         interface{} // 扩展信息
	CreatedAt              *gtime.Time //
	UpdatedAt              *gtime.Time //
	IsEnableAudit          interface{} // 是否开启审核功能
	StoreCertId            interface{} // 店铺资料认证状态(ENUM): 3210-未认证;   3220-认证中 ;  3230-已认证
	AuditRemark            interface{} // 审核备注
	CreatorStoreId         interface{} // 注册者实体ID
	CertifierStoreId       interface{} // 认证者实体ID
	OwnerUserId            interface{} // 店铺/门店/公司的所属者Owner，唯一主账号的user_id
	VisibleScope           interface{} // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享
	OtherContacter         interface{} // 其他联系人
}

type StoreInfoListInput struct {
	ml.BaseList
	Where StoreInfo // 查询条件
}

type StoreInfoListOutput struct {
	Items   []*entity.StoreInfo // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type StoreInfoListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
