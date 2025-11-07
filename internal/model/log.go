package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type (
	OptMsg struct {
		Field string      `json:"field"          ` // 字段
		From  interface{} `json:"from"          `  // 字段
		To    interface{} `json:"to"          `    // 字段
		Opt   OptEnum     `json:"opt"            ` // 操作
		Msg   string      `json:"msg"            ` // 信息
	}
	OptEnum string
)

type OptLogListInput struct {
	ml.BaseList
	Where do.OptLog // 查询条件
}

type OptLogListOutput = ml.Pagination[*entity.OptLog]

type LogActionInput struct {
	ActionId     string
	ActionTypeId string
	Result       bool
	Desc         string

	RelatedId  any
	Ext        any
	Request    any
	Response   any
	StoreId    uint
	ActionTime *gtime.Time
}

type LogActionListInput struct {
	ml.BaseList
	Where do.LogAction // 查询条件
}

type LogActionListOutput = ml.Pagination[*entity.LogAction]

type LogActionVo struct {
	UserId       int64       `json:"user_id"`        // 用户 id
	Username     string      `json:"username"`       // 用户名
	ActionId     string      `json:"action_id"`      // 行为id，如新增，编辑等
	ActionTypeId string      `json:"action_type_id"` // 操作类型，订单，商品等
	Desc         string      `json:"desc"`           // 操作描述
	Ext          string      `json:"ext"`            // 扩展内容，json 格式
	Result       bool        `json:"result"`         // 操作结果，是否成功
	ActionTime   *gtime.Time `json:"action_time"`    // 记录时间

	ActionName     string `json:"action_name"`
	ActionTypeName string `json:"action_type_name"`
	ResultStr      string `json:"result_str"`
}

type LogActionRelatedListInput struct {
	StoreId      uint `json:"store_id"`
	RelatedId    any  `json:"related_id"`
	ActionTypeId any  `json:"action_type_id"`
}

type LogActionRelatedListOutput = ml.Pagination[*LogActionVo]
