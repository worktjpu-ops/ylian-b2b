package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// PageModule is the golang structure of table sys_page_module for DAO operations like Where/Data.
type PageModule struct {
	g.Meta     `orm:"table:sys_page_module, do:true"`
	PmId       interface{} //
	PmName     interface{} // 模块名称
	PageId     interface{} //
	UserId     interface{} // 所属用户
	PmColor    interface{} // 颜色
	PmType     interface{} // 所在页面
	ModuleId   interface{} // 模版
	PmUtime    *gtime.Time // 更新时间
	PmOrder    interface{} // 排序
	PmEnable   interface{} // 是否显示
	PmHtml     interface{} // 模块html代码
	PmJson     interface{} // 模块JSON代码(JSON)
	SubsiteId  interface{} // 所属分站Id:0-总站
	PmPosition interface{} // column_left:content_top
}

type PageModuleListInput struct {
	ml.BaseList
	Where PageModule // 查询条件
}

type PageModuleListOutput struct {
	Items   []*entity.PageModule // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}

type PageModuleListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
