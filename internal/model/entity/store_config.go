// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreConfig is the golang structure for table store_config.
type StoreConfig struct {
	Key             string      `json:"key"               orm:"key"               ` // 配置编码
	MyStoreId       int64       `json:"my_store_id"       orm:"my_store_id"       ` // 配置者store_id; 配置者为颖链时store_id为0
	CustomerStoreId int64       `json:"customer_store_id" orm:"customer_store_id" ` // 被配置者store_id
	Title           string      `json:"title"             orm:"title"             ` // 配置标题
	Datatype        string      `json:"datatype"          orm:"datatype"          ` // 配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择
	Options         string      `json:"options"           orm:"options"           ` // 配置项
	Value           string      `json:"value"             orm:"value"             ` // 配置值
	DefaultValue    string      `json:"default_value"     orm:"default_value"     ` // 默认配置值
	Type            string      `json:"type"              orm:"type"              ` // 所属分类:s2b-供应商对采购商的配置; b2s-采购商对供应商的配置; y2s-颖链对供应商的配置; y2b-颖链对采购商的配置
	Note            string      `json:"note"              orm:"note"              ` // 配置注释
	Sort            int         `json:"sort"              orm:"sort"              ` // 配置排序:从小到大
	Enable          bool        `json:"enable"            orm:"enable"            ` // 是否启用(BOOL):0-禁用;1-启用
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` //
}
