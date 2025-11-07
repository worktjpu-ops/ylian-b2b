// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OptLog is the golang structure of table sys_opt_log for DAO operations like Where/Data.
type OptLog struct {
	g.Meta       `orm:"table:sys_opt_log, do:true"`
	Id           interface{} // 操作日志ID
	OptStoreId   interface{} // 操作人员所属店铺/门店/集团
	OptStoreType interface{} // 店铺类型
	OptUserId    interface{} // 操作用户
	OptObj       interface{} // 操作对象：buyer_cert 采购商认证；seller_cert 供应商认证；admin_audit 认证审核；protocol_price 协议价
	ObjStoreId   interface{} // 对象所属
	AssocObj     interface{} // 关联的对象: ref sys_opt_log.opt_obj
	AssocId      interface{} // 关联对象ID: ref sys_opt_log.id
	OptResult    interface{} // 操作结果；0 成功，1 失败
	OptErrMsg    interface{} // 操作错误信息
	OptMsg       interface{} // 操作信息
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
