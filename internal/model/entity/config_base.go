package entity

// ConfigBase is the golang structure for table config_base.
type ConfigBase struct {
	ConfigKey      string `json:"config_key"      ` // 配置编码
	ConfigTitle    string `json:"config_title"    ` // 配置标题
	ConfigDatatype string `json:"config_datatype" ` // 配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择
	ConfigOptions  string `json:"config_options"  ` // 配置项
	ConfigValue    string `json:"config_value"    ` // 配置值
	ConfigTypeId   uint   `json:"config_type_id"  ` // 所属分类
	ConfigNote     string `json:"config_note"     ` // 配置注释
	ConfigSort     uint   `json:"config_sort"     ` // 配置排序:从小到大
	ConfigEnable   bool   `json:"config_enable"   ` // 是否启用(BOOL):0-禁用;1-启用
	ConfigBuildin  bool   `json:"config_buildin"  ` // 系统内置(BOOL):1-是; 0-否
}
