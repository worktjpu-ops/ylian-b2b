package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PageModule is the golang structure for table page_module.
type PageModule struct {
	PmId       uint        `json:"pm_id"       ` //
	PmName     string      `json:"pm_name"     ` // 模块名称
	PageId     int64       `json:"page_id"     ` //
	UserId     uint        `json:"user_id"     ` // 所属用户
	PmColor    string      `json:"pm_color"    ` // 颜色
	PmType     string      `json:"pm_type"     ` // 所在页面
	ModuleId   string      `json:"module_id"   ` // 模版
	PmUtime    *gtime.Time `json:"pm_utime"    ` // 更新时间
	PmOrder    uint        `json:"pm_order"    ` // 排序
	PmEnable   uint        `json:"pm_enable"   ` // 是否显示
	PmHtml     string      `json:"pm_html"     ` // 模块html代码
	PmJson     string      `json:"pm_json"     ` // 模块JSON代码(JSON)
	SubsiteId  uint        `json:"subsite_id"  ` // 所属分站Id:0-总站
	PmPosition string      `json:"pm_position" ` // column_left:content_top
}
