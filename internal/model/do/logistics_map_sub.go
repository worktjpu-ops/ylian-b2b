// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// LogisticsMapSub is the golang structure of table trade_logistics_map_sub for DAO operations like Where/Data.
type LogisticsMapSub struct {
	g.Meta       `orm:"table:trade_logistics_map_sub, do:true"`
	Number       interface{} // 快递单号
	LogisticId   interface{} // 出货单编号
	StoreId      interface{} // 发放人店铺编号
	Key          interface{} // 授权码
	Company      interface{} // 订阅的快递公司的编码
	From         interface{} // 寄件地址
	To           interface{} // 收件地址
	Callbackurl  interface{} // 回调接口
	Salt         interface{} // 签名用随机字符串
	Phone        interface{} // 收寄件人的移动电话号码
	Mapconfigkey interface{} // 地图轨迹模板id
	Resultv2     interface{} // 表示开通行政区域解析功能。空：关闭（默认），3：开通行政区域解析功能以及物流轨迹增加物流状态名称 5: 开通行政解析功能以及物流轨迹增加物流高级状态名称、状态值并且返回出发、目的及当前城市信息
	ReturnCode   interface{} // 返回状态码
	Message      interface{} //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}

type LogisticsMapSubListInput struct {
	ml.BaseList
	Where LogisticsMapSub // 查询条件
}

type LogisticsMapSubListOutput struct {
	Items   []*entity.LogisticsMapSub // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}
