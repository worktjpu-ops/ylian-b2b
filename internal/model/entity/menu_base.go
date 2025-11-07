package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// MenuBase is the golang structure for table menu_base.
type MenuBase struct {
	MenuId         uint        `json:"menu_id"         ` // 菜单编号
	MenuParentId   uint        `json:"menu_parent_id"  ` // 菜单父编号
	MenuTitle      string      `json:"menu_title"      ` // 菜单名称
	MenuUrl        string      `json:"menu_url"        ` // 页面网址
	MenuName       string      `json:"menu_name"       ` // 组件名称
	MenuPath       string      `json:"menu_path"       ` // 组件路由
	MenuComponent  string      `json:"menu_component"  ` // 组件路径
	MenuRedirect   string      `json:"menu_redirect"   ` // 重定向
	MenuClose      bool        `json:"menu_close"      ` // 允许关闭(BOOL):0-禁止;1-允许
	MenuHidden     bool        `json:"menu_hidden"     ` // 是否隐藏(BOOL):0-展示;1-隐藏
	MenuEnable     bool        `json:"menu_enable"     ` // 是否启用(BOOL):0-禁用;1-启用
	MenuClass      string      `json:"menu_class"      ` // 样式class
	MenuIcon       string      `json:"menu_icon"       ` // 图标设置
	MenuDot        bool        `json:"menu_dot"        ` // 是否红点(BOOL):0-隐藏;1-显示
	MenuBubble     string      `json:"menu_bubble"     ` // 菜单标签
	MenuSort       uint        `json:"menu_sort"       ` // 菜单排序
	MenuType       uint        `json:"menu_type"       ` // 菜单类型(LIST):0-按钮;1-菜单
	MenuNote       string      `json:"menu_note"       ` // 备注
	MenuFunc       string      `json:"menu_func"       ` // 功能开启:设置config_key
	MenuRole       uint        `json:"menu_role"       ` // 角色类型(LIST):1-平台;2-商户;3-门店
	MenuParam      string      `json:"menu_param"      ` // url参数
	MenuPermission string      `json:"menu_permission" ` // 权限标识:后端地址
	MenuBuildin    bool        `json:"menu_buildin"    ` // 系统内置(BOOL):1-是; 0-否
	MenuTime       *gtime.Time `json:"menu_time"       ` // 最后更新时间
}
