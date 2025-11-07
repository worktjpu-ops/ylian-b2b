package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// PageBase is the golang structure of table sys_page_base for DAO operations like Where/Data.
type PageBase struct {
	g.Meta         `orm:"table:sys_page_base, do:true"`
	PageId         interface{} // 页面编号
	PageName       interface{} // 页面名称
	StoreId        interface{} // 所属店铺
	UserId         interface{} // 所属用户
	SubsiteId      interface{} // 所属分站:0-总站
	PageBuildin    interface{} // 是否内置(BOOL):0-否;1-是
	PageType       interface{} // 类型(ENUM):1-WAP;2-PC;3-APP
	PageTpl        interface{} // 页面布局模板
	AppId          interface{} // 所属APP
	PageCode       interface{} // 页面代码
	PageNav        interface{} // 导航数据
	PageConfig     interface{} // 页面配置
	PageShareTitle interface{} // 分享标题
	PageShareImage interface{} // 分享图片
	PageQrcode     interface{} // 分享二维码
	PageIndex      interface{} // 是否首页(BOOL):0-非首页;1-首页
	PageGb         interface{} // 拼团首页(BOOL):0-非首页;1-首页
	PageActivity   interface{} // 活动首页(BOOL):0-非首页;1-首页
	PagePoint      interface{} // 积分首页(BOOL):0-非首页;1-首页
	PageGbs        interface{} // 团购首页(BOOL):0-非首页;1-首页
	PagePackage    interface{} // 组合套餐(BOOL):0-非首页;1-首页
	PagePfgb       interface{} // 批发团购首页(BOOL):0-非首页;1-首页
	PageSns        interface{} // 社区(BOOL):0-非首页;1-首页
	PageArticle    interface{} // 资讯(BOOL):0-非首页;1-首页
	PageZerobuy    interface{} // 零元购区(BOOL):0-否;1-是
	PageHigharea   interface{} // 高额返区(BOOL):0-否;1-是
	PageTaday      interface{} // 今日爆款(BOOL):0-否;1-是
	PageEveryday   interface{} // 每日好店(BOOL):0-否;1-是
	PageSecondkill interface{} // 整点秒杀(BOOL):0-否;1-是
	PageSecondday  interface{} // 天天秒淘(BOOL):0-否;1-是
	PageRura       interface{} // 设置土特产(BOOL):0-否;1-是
	PageLikeyou    interface{} // 用户页banner(BOOL):0-否;1-是
	PageExchange   interface{} // 兑换专区(BOOL):0-否;1-是
	PageNew        interface{} // 新品首发(BOOL):0-否;1-是
	PageNewperson  interface{} // 新人优惠(BOOL):0-否;1-是
	PageUpgrade    interface{} // 升级VIP(BOOL):0-否;1-是
	PageMessage    interface{} // 信息发布(BOOL):0-否;1-是
	PageRelease    interface{} // 是否发布(BOOL):0-否;1-是
}

type PageBaseListInput struct {
	ml.BaseList
	Where PageBase // 查询条件
}

type PageBaseListOutput struct {
	Items   []*entity.PageBase // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type PageBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
