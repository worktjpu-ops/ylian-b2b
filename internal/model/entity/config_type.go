package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ConfigType is the golang structure for table config_type.
type ConfigType struct {
	ConfigTypeId      uint        `json:"config_type_id"      ` // 分组编号
	ConfigTypeName    string      `json:"config_type_name"    ` // 分组名称
	ConfigTypeSort    uint        `json:"config_type_sort"    ` // 分组排序:从小到大
	ConfigTypeEnable  bool        `json:"config_type_enable"  ` // 是否有效(BOOL):0-禁用;1-启用
	ConfigTypeBuildin bool        `json:"config_type_buildin" ` // 系统内置(BOOL):1-是; 0-否
	UpdateTime        *gtime.Time `json:"update_time"         ` // 更新时间
	CreateTime        *gtime.Time `json:"create_time"         ` // 添加时间
	ConfigTypeModule  uint        `json:"config_type_module"  ` // 所属模块(ENUM):1001-站点设置;1002-上传设置;1003-运营设置;1004-财务设置;
}
