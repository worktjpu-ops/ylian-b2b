package buyer

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// YlBuyerManageAddReq 添加采购商请求
//type YlBuyerManageAddReq struct {
//	g.Meta `path:"/manage/buyer/buyerManage/add" tags:"添加采购商" method:"post" summary:"采购商添加接口"`

//	StoreId                uint   `json:"store_id"       `                      // 采购商编号
//	StoreName              string `json:"store_name"         `                  // 采购商名称
//	StoreAddress           string `json:"store_address"        `                // 采购商地址
//	CompanyContacter       string `json:"company_contacter"            `        // 采购商联系人
//	CompanyPhone           string `json:"company_phone"            `            // 采购商联系电话
//	CompanyBusinessLicense string `json:"company_business_license"            ` // 采购商营业执照
//	CompanyCode            string `json:"company_code"            `             // 采购商推荐码
//}

// YlBuyerManageAddRes 添加采购商响应
//type YlBuyerManageAddRes struct {
//	StoreId int64 `json:"store_id"              ` // 采购商编号
//}

// YlBuyerManageEditReq 采购商编辑请求
type YlBuyerManageEditReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/edit" tags:"采购商编辑" method:"post" summary:"采购商编辑接口"  auth:"res:YlBuyerManager:u"`

	StoreId                uint   `json:"store_id"              `               // 采购商编号
	StoreName              string `json:"store_name"         `                  // 采购商名称
	StoreAddress           string `json:"store_address"        `                // 采购商地址
	CompanyContacter       string `json:"company_contacter"            `        // 采购商联系人
	CompanyPhone           string `json:"company_phone"            `            // 采购商联系电话
	CompanyBusinessLicense string `json:"company_business_license"            ` // 采购商营业执照
	CompanyCode            string `json:"company_code"            `             // 采购商推荐码

	StoreType       uint   `json:"store_type"               ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       string `json:"store_logo"               ` // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        ` // 省份
	StoreProvince   string `json:"store_province"           ` // 省份
	StoreCityId     int64  `json:"store_city_id"            ` // 市
	StoreCity       string `json:"store_city"               ` // 市
	StoreCountyId   int64  `json:"store_county_id"          ` // 县区
	StoreCounty     string `json:"store_county"             ` // 县区
	StoreStateId    string `json:"store_state_id"          `  //审核状态

	CompanyNature string `json:"company_nature"             ` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"               ` // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo       string `json:"company_exp_info"               ` // 额外认证信息
	CompanyDoorHeadPhoto string `json:"company_door_head_photo"        ` //门头照
}

// YlBuyerManageEditRes 采购商编辑响应
type YlBuyerManageEditRes struct {
	AffectedRow int64 `json:"affected_row"              ` //影响行数，1说明成功编辑一行，0说明失败
}

// YlBuyerManageListReq 采购商管理list请求
type YlBuyerManageListReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/list" tags:"采购商管理" method:"get" summary:"采购商管理list接口" auth:"res:YlBuyerManager:r"`
	ml.BaseList

	StoreName string `json:"store_name"  dc:"搜索关键词"`
	model.TimeRange
	ActiveUserType string `json:"active_user_type"  where:"EQ"     `
	StoreType      int    `json:"store_type"  d:"1"              ` // 店铺类型: 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
	//StoreNameLike string `json:"store_name_like"  dc:"搜索关键词"`
}

type YlBuyerManageListRes struct {
	Items   []*entity.BuyerManage `json:"items"`   // 列表
	Page    int                   `json:"page"`    // 分页号码
	Total   int                   `json:"total"`   // 总页数
	Records int                   `json:"records"` // 数据总数
	Size    int                   `json:"size"`    // 单页数量
}

// YlBuyerManageStatisticsReq 采购商管理Statistics请求
type YlBuyerManageStatisticsReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/statistics" tags:"采购商管理" method:"get" summary:"采购商管理Statistics接口" auth:"res:YlBuyerManager:r"`

	model.TimeRange
	StoreType model.StoreTypeEnum `json:"store_type"  d:"1"              ` // 店铺类型(ENUM): 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
}

type YlBuyerManageStatisticsRes struct {
	AAuCount            int `json:"a_au_count"`             // A类活跃客户数
	BAuCount            int `json:"b_au_count"`             // B类活跃客户数
	CAuCount            int `json:"c_au_count"`             // C类活跃客户数
	InAuCount           int `json:"in_au_count"`            // 非活跃客户数
	WithoutPayUserCount int `json:"without_pay_user_count"` // 未支付客户数
	NewUserCount        int `json:"new_user_count"`         // 新增客户数
	TotalUserCount      int `json:"total_user_count"`       // 全部客户数
}

type YlBuyerBaseListReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/baseList" tags:"采购商基础信息表" method:"get" summary:"采购商列表接口"  auth:"res:YlBuyerManager:r"`

	Search string `json:"search"      ` // 搜索
}

type YlBuyerBaseListRes []*entity.StoreBase

// YlBuyerManageDisableReq 采购商主体账号禁用请求
type YlBuyerManageDisableReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/accountDisable" tags:"禁用账号" method:"post" summary:"禁用账号接口"  auth:"res:YlBuyerManager:u"`

	StoreId uint `json:"store_id"              ` // 供应商编号
}

// YlBuyerManageDisableRes 采购商主体账号禁用响应
type YlBuyerManageDisableRes struct {
	AffectedUsers []uint `json:"affected_users"              ` //禁用所有的user账号，都返回其userid
}

// YlBuyerManageEnableReq 采购商主体账号启用请求
type YlBuyerManageEnableReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/accountEnable" tags:"启用账号" method:"post" summary:"启用账号接口"  auth:"res:YlBuyerManager:u"`

	StoreId uint `json:"store_id"              ` // 采购商编号
}

// YlBuyerManageEnableRes 采购商主体账号启用响应
type YlBuyerManageEnableRes struct {
	AffectedUsers []uint `json:"affected_users"              ` //启用所有的user账号，都返回其userid
}

// YlBuyerManageAuditReq 采购商认证审核
type YlBuyerManageAuditReq struct {
	g.Meta `path:"/manage/buyer/buyerManage/audit" tags:"采购商认证审核" method:"post" summary:"采购商认证审核"  auth:"res:YlBuyerManager:u"`

	StoreId    uint `json:"store_id"              `    //
	AuditState uint `json:"audit_state"              ` //
}

// YlBuyerManageAuditRes 采购商认证审核
type YlBuyerManageAuditRes struct {
}
