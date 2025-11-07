package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DictItem is the golang structure of table sys_dict_item for DAO operations like Where/Data.
type DictItem struct {
	g.Meta          `orm:"table:sys_dict_item, do:true"`
	DictItemId      interface{} // 字典项编号
	DictItemName    interface{} // 字典项名称
	DictItemCode    interface{} // 字典项值
	DictId          interface{} // 字典类型
	DictItemStatus  interface{} // 是否使用(BOOL):0-未用;1-使用
	DictItemNote    interface{} // 备注
	DictItemSort    interface{} // 显示顺序
	DictItemEnable  interface{} // 是否启用(BOOL):0-禁用;1-启用
	DictItemBuildin interface{} // 系统内置(BOOL):1-是; 0-否
}

type DictItemListInput struct {
	ml.BaseList
	Where DictItem // 查询条件
}

type DictItemListOutput struct {
	Items   []*entity.DictItem // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type DictItemListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
