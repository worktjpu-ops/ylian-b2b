// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreConfig is the golang structure of table shop_store_config for DAO operations like Where/Data.
type StoreConfig struct {
	g.Meta          `orm:"table:shop_store_config, do:true"`
	Key             interface{} // 配置编码
	MyStoreId       interface{} // 配置者store_id; 配置者为颖链时store_id为0
	CustomerStoreId interface{} // 被配置者store_id
	Title           interface{} // 配置标题
	Datatype        interface{} // 配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择
	Options         interface{} // 配置项
	Value           interface{} // 配置值
	DefaultValue    interface{} // 默认配置值
	Type            interface{} // 所属分类:s2b-供应商对采购商的配置; b2s-采购商对供应商的配置; y2s-颖链对供应商的配置; y2b-颖链对采购商的配置
	Note            interface{} // 配置注释
	Sort            interface{} // 配置排序:从小到大
	Enable          interface{} // 是否启用(BOOL):0-禁用;1-启用
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}
