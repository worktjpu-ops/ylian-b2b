package entity

// PageBase is the golang structure for table page_base.
type PageBase struct {
	PageId         uint64 `json:"page_id"          ` // 页面编号
	PageName       string `json:"page_name"        ` // 页面名称
	StoreId        uint   `json:"store_id"         ` // 所属店铺
	UserId         uint   `json:"user_id"          ` // 所属用户
	SubsiteId      uint   `json:"subsite_id"       ` // 所属分站:0-总站
	PageBuildin    bool   `json:"page_buildin"     ` // 是否内置(BOOL):0-否;1-是
	PageType       uint   `json:"page_type"        ` // 类型(ENUM):1-WAP;2-PC;3-APP
	PageTpl        uint   `json:"page_tpl"         ` // 页面布局模板
	AppId          uint   `json:"app_id"           ` // 所属APP
	PageCode       string `json:"page_code"        ` // 页面代码
	PageNav        string `json:"page_nav"         ` // 导航数据
	PageConfig     string `json:"page_config"      ` // 页面配置
	PageShareTitle string `json:"page_share_title" ` // 分享标题
	PageShareImage string `json:"page_share_image" ` // 分享图片
	PageQrcode     string `json:"page_qrcode"      ` // 分享二维码
	PageIndex      bool   `json:"page_index"       ` // 是否首页(BOOL):0-非首页;1-首页
	PageGb         bool   `json:"page_gb"          ` // 拼团首页(BOOL):0-非首页;1-首页
	PageActivity   bool   `json:"page_activity"    ` // 活动首页(BOOL):0-非首页;1-首页
	PagePoint      bool   `json:"page_point"       ` // 积分首页(BOOL):0-非首页;1-首页
	PageGbs        bool   `json:"page_gbs"         ` // 团购首页(BOOL):0-非首页;1-首页
	PagePackage    bool   `json:"page_package"     ` // 组合套餐(BOOL):0-非首页;1-首页
	PagePfgb       bool   `json:"page_pfgb"        ` // 批发团购首页(BOOL):0-非首页;1-首页
	PageSns        bool   `json:"page_sns"         ` // 社区(BOOL):0-非首页;1-首页
	PageArticle    bool   `json:"page_article"     ` // 资讯(BOOL):0-非首页;1-首页
	PageZerobuy    bool   `json:"page_zerobuy"     ` // 零元购区(BOOL):0-否;1-是
	PageHigharea   bool   `json:"page_higharea"    ` // 高额返区(BOOL):0-否;1-是
	PageTaday      bool   `json:"page_taday"       ` // 今日爆款(BOOL):0-否;1-是
	PageEveryday   bool   `json:"page_everyday"    ` // 每日好店(BOOL):0-否;1-是
	PageSecondkill bool   `json:"page_secondkill"  ` // 整点秒杀(BOOL):0-否;1-是
	PageSecondday  bool   `json:"page_secondday"   ` // 天天秒淘(BOOL):0-否;1-是
	PageRura       bool   `json:"page_rura"        ` // 设置土特产(BOOL):0-否;1-是
	PageLikeyou    bool   `json:"page_likeyou"     ` // 用户页banner(BOOL):0-否;1-是
	PageExchange   bool   `json:"page_exchange"    ` // 兑换专区(BOOL):0-否;1-是
	PageNew        bool   `json:"page_new"         ` // 新品首发(BOOL):0-否;1-是
	PageNewperson  bool   `json:"page_newperson"   ` // 新人优惠(BOOL):0-否;1-是
	PageUpgrade    bool   `json:"page_upgrade"     ` // 升级VIP(BOOL):0-否;1-是
	PageMessage    bool   `json:"page_message"     ` // 信息发布(BOOL):0-否;1-是
	PageRelease    bool   `json:"page_release"     ` // 是否发布(BOOL):0-否;1-是
}
