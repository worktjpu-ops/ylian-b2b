package entity

// PagePcNav is the golang structure for table page_pc_nav.
type PagePcNav struct {
	NavId           uint   `json:"nav_id"            ` // 导航编号
	NavType         uint   `json:"nav_type"          ` // 类别(ENUM):0-自定义导航;1-商品分类;2-文章导航;3-活动导航
	NavItemId       uint   `json:"nav_item_id"       ` // 类别内容编号
	NavTitle        string `json:"nav_title"         ` // 导航标题
	NavUrl          string `json:"nav_url"           ` // 导航链接(HTML)
	NavPosition     uint   `json:"nav_position"      ` // 导航位置(ENUM):0-头部;1-中部;2-底部
	NavTargetBlank  bool   `json:"nav_target_blank"  ` // 是否以新窗口打开(BOOL):1-是; 0-否
	NavImage        string `json:"nav_image"         ` // 导航图片
	NavDropdownMenu string `json:"nav_dropdown_menu" ` // 导航下拉内容(HTML)
	NavOrder        uint   `json:"nav_order"         ` // 排序
	NavEnable       bool   `json:"nav_enable"        ` // 是否启用(BOOL):1-是; 0-否
	NavBuildin      uint   `json:"nav_buildin"       ` // 系统内置(ENUM):1-是; 0-否
}
