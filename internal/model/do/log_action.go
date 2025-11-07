// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// LogAction is the golang structure of table sys_log_action for DAO operations like Where/Data.
type LogAction struct {
	g.Meta       `orm:"table:sys_log_action, do:true"`
	LogId        interface{} // 日志编号
	UserId       interface{} // 用户 id
	UserAccount  interface{} // 用户账号
	Username     interface{} // 用户名
	StoreId      interface{} // 店铺 id
	ActionId     interface{} // 行为id，如新增，编辑等
	ActionTypeId interface{} // 操作类型，订单，商品等
	Desc         interface{} // 操作描述
	RelatedId    interface{} // 关联id
	Ext          interface{} // 扩展内容，json 格式
	Url          interface{} // 请求 url
	Method       interface{} // 请求方法
	Request      interface{} // 请求内容
	Response     interface{} // 响应内容
	Ip           interface{} // 操作 IP
	Result       interface{} // 操作结果，是否成功
	TraceId      interface{} // 跟踪 id
	ActionTime   *gtime.Time // 记录时间
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
}
