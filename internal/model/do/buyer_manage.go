package do

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// BuyerManage is the golang structure of table shop_store_base, shop_store_info for DAO operations like Where/Data.
type BuyerManage struct {
	//g.Meta       `orm:"table:shop_store_base, do:true"` //bran.ox
	StoreId                interface{} // 采购商编号
	StoreName              interface{} // 采购商名称
	StoreAddress           interface{} // 采购商地址
	CompanyContacter       interface{} // 采购商联系人
	CompanyPhone           interface{} //联系电话
	CompanyBusinessLicense interface{} //营业执照
	CompanyCode            interface{} //推荐码

	//new bran.ox.ouhe
	StoreType       interface{} // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       interface{} // 店铺logo
	StoreProvinceId interface{} // 省份
	StoreProvince   interface{} // 省份
	StoreCityId     interface{} // 市
	StoreCity       interface{} // 市
	StoreCountyId   interface{} // 县区
	StoreCounty     interface{} // 县区

	CompanyNature interface{} // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   interface{} // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo interface{} //额外认证信息
	StoreStateId   interface{} //审核信息

	CompanyDoorHeadPhoto interface{} //门头照
}

type BuyerManageListInput struct {
	ml.BaseList
	Where          BuyerManage // 查询条件
	StoreNameLike  string
	StartTime      *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	EndTime        *gtime.Time `json:"end_time"   dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	ActiveUserType string      `json:"active_user_type"  where:"EQ"     `
	StoreType      int         `json:"store_type"                ` // 店铺类型: 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
}

type BuyerManageListOutput struct {
	Items   []*entity.BuyerManage // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}
