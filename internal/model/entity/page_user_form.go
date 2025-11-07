package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PageUserForm is the golang structure for table page_user_form.
type PageUserForm struct {
	UserFormId       uint64      `json:"user_form_id"       ` // 页面编号
	PageId           uint64      `json:"page_id"            ` // 所属店铺
	UserId           uint        `json:"user_id"            ` // 所属用户
	UserNickname     string      `json:"user_nickname"      ` // 用户昵称
	UserFormData     string      `json:"user_form_data"     ` // 提交数据
	FormQuestionData string      `json:"form_question_data" ` // 表单数据
	UserFormTime     *gtime.Time `json:"user_form_time"     ` // 提交时间
	StoreId          uint        `json:"store_id"           ` // 商家编号
}
