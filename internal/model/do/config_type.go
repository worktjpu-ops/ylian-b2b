package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ConfigType is the golang structure of table sys_config_type for DAO operations like Where/Data.
type ConfigType struct {
	g.Meta            `orm:"table:sys_config_type, do:true"`
	ConfigTypeId      interface{} // 分组编号
	ConfigTypeName    interface{} // 分组名称
	ConfigTypeSort    interface{} // 分组排序:从小到大
	ConfigTypeEnable  interface{} // 是否有效(BOOL):0-禁用;1-启用
	ConfigTypeBuildin interface{} // 系统内置(BOOL):1-是; 0-否
	UpdateTime        *gtime.Time // 更新时间
	CreateTime        *gtime.Time // 添加时间
	ConfigTypeModule  interface{} // 所属模块(ENUM):1001-站点设置;1002-上传设置;1003-运营设置;1004-财务设置;
}

type ConfigTypeListInput struct {
	ml.BaseList
	Where ConfigType // 查询条件
}

type ConfigTypeListOutput struct {
	Items   []*entity.ConfigType // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}

type ConfigTypeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
