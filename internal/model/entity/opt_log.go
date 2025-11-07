// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OptLog is the golang structure for table opt_log.
type OptLog struct {
	Id           int64       `json:"id"             orm:"id"             ` // 操作日志ID
	OptStoreId   uint        `json:"opt_store_id"   orm:"opt_store_id"   ` // 操作人员所属店铺/门店/集团
	OptStoreType int         `json:"opt_store_type" orm:"opt_store_type" ` // 店铺类型
	OptUserId    uint64      `json:"opt_user_id"    orm:"opt_user_id"    ` // 操作用户
	OptObj       string      `json:"opt_obj"        orm:"opt_obj"        ` // 操作对象：buyer_cert 采购商认证；seller_cert 供应商认证；admin_audit 认证审核；protocol_price 协议价
	ObjStoreId   uint        `json:"obj_store_id"   orm:"obj_store_id"   ` // 对象所属
	AssocObj     string      `json:"assoc_obj"      orm:"assoc_obj"      ` // 关联的对象: ref sys_opt_log.opt_obj
	AssocId      int64       `json:"assoc_id"       orm:"assoc_id"       ` // 关联对象ID: ref sys_opt_log.id
	OptResult    int64       `json:"opt_result"     orm:"opt_result"     ` // 操作结果；0 成功，1 失败
	OptErrMsg    string      `json:"opt_err_msg"    orm:"opt_err_msg"    ` // 操作错误信息
	OptMsg       string      `json:"opt_msg"        orm:"opt_msg"        ` // 操作信息
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
