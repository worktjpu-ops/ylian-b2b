package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// PagePcNav is the golang structure of table sys_page_pc_nav for DAO operations like Where/Data.
type PagePcNav struct {
	g.Meta          `orm:"table:sys_page_pc_nav, do:true"`
	NavId           interface{} // 导航编号
	NavType         interface{} // 类别(ENUM):0-自定义导航;1-商品分类;2-文章导航;3-活动导航
	NavItemId       interface{} // 类别内容编号
	NavTitle        interface{} // 导航标题
	NavUrl          interface{} // 导航链接(HTML)
	NavPosition     interface{} // 导航位置(ENUM):0-头部;1-中部;2-底部
	NavTargetBlank  interface{} // 是否以新窗口打开(BOOL):1-是; 0-否
	NavImage        interface{} // 导航图片
	NavDropdownMenu interface{} // 导航下拉内容(HTML)
	NavOrder        interface{} // 排序
	NavEnable       interface{} // 是否启用(BOOL):1-是; 0-否
	NavBuildin      interface{} // 系统内置(ENUM):1-是; 0-否
}

type PagePcNavListInput struct {
	ml.BaseList
	Where PagePcNav // 查询条件
}

type PagePcNavListOutput struct {
	Items   []*entity.PagePcNav // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type PagePcNavListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
