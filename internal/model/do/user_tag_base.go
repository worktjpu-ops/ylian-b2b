package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserTagBase is the golang structure of table account_user_tag_base for DAO operations like Where/Data.
type UserTagBase struct {
	g.Meta     `orm:"table:account_user_tag_base, do:true"`
	TagId      interface{} // 标签编码
	TagTitle   interface{} // 标签标题
	TagGroupId interface{} // 所属分类
	TagSort    interface{} // 配置排序:从小到大
	TagEnable  interface{} // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin interface{} // 系统内置(BOOL):1-是; 0-否
}

type UserTagBaseListInput struct {
	ml.BaseList
	Where UserTagBase // 查询条件
}

type UserTagBaseListOutput struct {
	Items   []*entity.UserTagBase // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type UserTagBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
