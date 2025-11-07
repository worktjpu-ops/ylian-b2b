// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// YopHistory is the golang structure of table pay_yop_history for DAO operations like Where/Data.
type YopHistory struct {
	g.Meta    `orm:"table:pay_yop_history, do:true"`
	Pid       interface{} // 自增 id
	TraceId   interface{} // 请求 id
	Method    interface{} // 请求方法
	Url       interface{} // 请求 url
	ReqBody   interface{} // 请求 body
	ResBody   interface{} // 响应 body
	CallType  interface{} // 请求类型，request、notify
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time //
}
