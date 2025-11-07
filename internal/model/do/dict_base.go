package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DictBase is the golang structure of table sys_dict_base for DAO operations like Where/Data.
type DictBase struct {
	g.Meta      `orm:"table:sys_dict_base, do:true"`
	DictId      interface{} // 主键编号
	DictName    interface{} // 字典名称
	DictSort    interface{} // 显示顺序:从小到大
	DictNote    interface{} // 字典备注
	DictEnable  interface{} // 是否启用(BOOL):0-禁用;1-启用
	DictBuildin interface{} // 系统内置(BOOL):1-是; 0-否
}

type DictBaseListInput struct {
	ml.BaseList
	Where DictBase // 查询条件
}

type DictBaseListOutput struct {
	Items   []*entity.DictBase // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type DictBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
