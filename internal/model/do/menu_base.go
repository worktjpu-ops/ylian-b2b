package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// MenuBase is the golang structure of table admin_menu_base for DAO operations like Where/Data.
type MenuBase struct {
	g.Meta         `orm:"table:admin_menu_base2, do:true"`
	MenuId         interface{} // 菜单编号
	MenuParentId   interface{} // 菜单父编号
	MenuTitle      interface{} // 菜单名称
	MenuUrl        interface{} // 页面网址
	MenuName       interface{} // 组件名称
	MenuPath       interface{} // 组件路由
	MenuComponent  interface{} // 组件路径
	MenuRedirect   interface{} // 重定向
	MenuClose      interface{} // 允许关闭(BOOL):0-禁止;1-允许
	MenuHidden     interface{} // 是否隐藏(BOOL):0-展示;1-隐藏
	MenuEnable     interface{} // 是否启用(BOOL):0-禁用;1-启用
	MenuClass      interface{} // 样式class
	MenuIcon       interface{} // 图标设置
	MenuDot        interface{} // 是否红点(BOOL):0-隐藏;1-显示
	MenuBubble     interface{} // 菜单标签
	MenuSort       interface{} // 菜单排序
	MenuType       interface{} // 菜单类型(LIST):0-按钮;1-菜单
	MenuNote       interface{} // 备注
	MenuFunc       interface{} // 功能开启:设置config_key
	MenuRole       interface{} // 角色类型(LIST):1-平台;2-商户;3-门店
	MenuParam      interface{} // url参数
	MenuPermission interface{} // 权限标识:后端地址
	MenuBuildin    interface{} // 系统内置(BOOL):1-是; 0-否
	MenuTime       *gtime.Time // 最后更新时间
}

type MenuBaseListInput struct {
	ml.BaseList
	Where MenuBase // 查询条件
}

type MenuBaseListOutput struct {
	Items   []*entity.MenuBase // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type MenuBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
