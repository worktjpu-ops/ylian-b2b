package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreExpressLogistics is the golang structure for table store_express_logistics.
type StoreExpressLogistics struct {
	LogisticsId        uint        `json:"logistics_id"         ` // 出货单编号
	StoreId            uint        `json:"store_id"             ` // 店铺编号
	ChainId            uint        `json:"chain_id"             ` // 门店编号
	LogisticsName      string      `json:"logistics_name"       ` // 物流名称
	LogisticsPinyin    string      `json:"logistics_pinyin"     ` // 物流拼音
	LogisticsNumber    uint        `json:"logistics_number"     ` // 公司编号
	LogisticsState     bool        `json:"logistics_state"      ` // 面单状态(BOOL):1-启用;0-禁用
	ExpressId          uint        `json:"express_id"           ` // 快递编号
	ExpressName        string      `json:"express_name"         ` // 快递名称
	LogisticsIsDefault bool        `json:"logistics_is_default" ` // 是否为默认(BOOL):1-默认;0-非默认
	LogisticsIntl      string      `json:"logistics_intl"       ` // 国家编码
	LogisticsMobile    string      `json:"logistics_mobile"     ` // 联系手机
	LogisticsContacter string      `json:"logistics_contacter"  ` // 联系人
	LogisticsAddress   string      `json:"logistics_address"    ` // 联系地址
	LogisticsFee       string      `json:"logistics_fee"        ` // 物流运费
	LogisticsIsEnable  bool        `json:"logistics_is_enable"  ` // 是否启用(BOOL):1-启用;0-禁用
	CreateTime         *gtime.Time `json:"create_time"          ` // 创建时间
}
