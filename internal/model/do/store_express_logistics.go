package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreExpressLogistics is the golang structure of table shop_store_express_logistics for DAO operations like Where/Data.
type StoreExpressLogistics struct {
	g.Meta             `orm:"table:shop_store_express_logistics, do:true"`
	LogisticsId        interface{} // 出货单编号
	StoreId            interface{} // 店铺编号
	ChainId            interface{} // 门店编号
	LogisticsName      interface{} // 物流名称
	LogisticsPinyin    interface{} // 物流拼音
	LogisticsNumber    interface{} // 公司编号
	LogisticsState     interface{} // 面单状态(BOOL):1-启用;0-禁用
	ExpressId          interface{} // 快递编号
	ExpressName        interface{} // 快递名称
	LogisticsIsDefault interface{} // 是否为默认(BOOL):1-默认;0-非默认
	LogisticsIntl      interface{} // 国家编码
	LogisticsMobile    interface{} // 联系手机
	LogisticsContacter interface{} // 联系人
	LogisticsAddress   interface{} // 联系地址
	LogisticsFee       interface{} // 物流运费
	LogisticsIsEnable  interface{} // 是否启用(BOOL):1-启用;0-禁用
	CreateTime         *gtime.Time // 创建时间
}

type StoreExpressLogisticsListInput struct {
	ml.BaseList
	Where StoreExpressLogistics // 查询条件
}

type StoreExpressLogisticsListOutput struct {
	Items   []*entity.StoreExpressLogistics // 列表
	Page    int                             // 分页号码
	Total   int                             // 总页数
	Records int                             // 数据总数
	Size    int                             // 单页数量
}

type StoreExpressLogisticsListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
