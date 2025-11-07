package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreTransportType is the golang structure of table shop_store_transport_type for DAO operations like Where/Data.
type StoreTransportType struct {
	g.Meta                     `orm:"table:shop_store_transport_type, do:true"`
	TransportTypeId            interface{} // 物流及售卖区域编号
	TransportTypeName          interface{} // 模板名称
	StoreId                    interface{} // 所属店铺
	ChainId                    interface{} // 門店编号
	TransportTypePricingMethod interface{} // 计费规则(ENUM):1-按件数;2-按重量;3-按体积
	TransportTypeFreightFree   interface{} // 免运费额度
	TransportTypeBuildin       interface{} // 系统内置(BOOL):0-非内置;1-内置
	TransportTypeFree          interface{} // 全免运费(BOOL):0-不全免;1-全免（不限制地区且免运费）
	UpdateTime                 *gtime.Time // 编辑时间
}

type StoreTransportTypeListInput struct {
	ml.BaseList
	Where StoreTransportType // 查询条件
}

type StoreTransportTypeListOutput struct {
	Items   []*entity.StoreTransportType // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}

type StoreTransportTypeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
