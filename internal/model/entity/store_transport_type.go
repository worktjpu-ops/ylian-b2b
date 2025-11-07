package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreTransportType is the golang structure for table store_transport_type.
type StoreTransportType struct {
	TransportTypeId            uint        `json:"transport_type_id"             ` // 物流及售卖区域编号
	TransportTypeName          string      `json:"transport_type_name"           ` // 模板名称
	StoreId                    uint        `json:"store_id"                      ` // 所属店铺
	ChainId                    uint        `json:"chain_id"                      ` // 門店编号
	TransportTypePricingMethod uint        `json:"transport_type_pricing_method" ` // 计费规则(ENUM):1-按件数;2-按重量;3-按体积
	TransportTypeFreightFree   float64     `json:"transport_type_freight_free"   ` // 免运费额度
	TransportTypeBuildin       bool        `json:"transport_type_buildin"        ` // 系统内置(BOOL):0-非内置;1-内置
	TransportTypeFree          bool        `json:"transport_type_free"           ` // 全免运费(BOOL):0-不全免;1-全免（不限制地区且免运费）
	UpdateTime                 *gtime.Time `json:"update_time"                   ` // 编辑时间
}
