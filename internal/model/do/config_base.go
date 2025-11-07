package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ConfigBase is the golang structure of table sys_config_base for DAO operations like Where/Data.
type ConfigBase struct {
	g.Meta         `orm:"table:sys_config_base, do:true"`
	ConfigKey      interface{} // 配置编码
	ConfigTitle    interface{} // 配置标题
	ConfigDatatype interface{} // 配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择
	ConfigOptions  interface{} // 配置项
	ConfigValue    interface{} // 配置值
	ConfigTypeId   interface{} // 所属分类
	ConfigNote     interface{} // 配置注释
	ConfigSort     interface{} // 配置排序:从小到大
	ConfigEnable   interface{} // 是否启用(BOOL):0-禁用;1-启用
	ConfigBuildin  interface{} // 系统内置(BOOL):1-是; 0-否
}
