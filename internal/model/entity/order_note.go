// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderNote is the golang structure for table order_note.
type OrderNote struct {
	Id          int64       `json:"id"           orm:"id"           ` // 发货地址编号
	ObjId       string      `json:"obj_id"       orm:"obj_id"       ` // 对象编号
	StoreId     uint        `json:"store_id"     orm:"store_id"     ` // 店铺编号
	UserId      uint        `json:"user_id"      orm:"user_id"      ` // 用户编号
	UserAccount string      `json:"user_account" orm:"user_account" ` // 用户账号
	Note        string      `json:"note"         orm:"note"         ` // 备注留言
	NoteType    string      `json:"note_type"    orm:"note_type"    ` // 类型： b_note:买家留言，s_note:卖家备注
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` //
}
