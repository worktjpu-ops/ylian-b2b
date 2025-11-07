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

// LogisticsMapPoll is the golang structure of table trade_logistics_map_poll for DAO operations like Where/Data.
type LogisticsMapPoll struct {
	g.Meta      `orm:"table:trade_logistics_map_poll, do:true"`
	Nu          interface{} // 单号
	LogisticId  interface{} //
	StoreId     interface{} // 发放人店铺编号
	Xstatus     interface{} // 监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送
	Xbillstatus interface{} // 包括got、sending、check三个状态
	Xmessage    interface{} // 监控状态相关消息
	Message     interface{} // 消息体
	State       interface{} // 快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个主状态
	Status      interface{} // 通讯状态
	Condition   interface{} //
	Ischeck     interface{} // 是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段
	Com         interface{} // 快递公司编码,一律用小写字母
	TrailUrl    interface{} // 轨迹地图链接
	ArrivalTime interface{} // 预计到达时间
	TotalTime   interface{} // 平均耗时
	RemainTime  interface{} // 到达还需多少时间
	IsLoop      interface{} // 是否存在环路
	RouteInfo   interface{} //
	Data        interface{} //
	Param       interface{} //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

type LogisticsMapPollListInput struct {
	ml.BaseList
	Where LogisticsMapPoll // 查询条件
}

type LogisticsMapPollListOutput struct {
	Items   []*entity.LogisticsMapPoll // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
