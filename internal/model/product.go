package model

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductItemForOrderVo 商品下单使用结构体
type ProductItemForOrderVo struct {
	entity.ProductItem
	ActivityInfo  *ActivityInfoVo         `json:"activity_info"` // 活动信息
	WarehouseItem []*entity.WarehouseItem `json:"warehouse_item"`

	// product_base
	ProductName     string `json:"product_name"`      // SPU商品名称
	ProductTips     string `json:"product_tips"`      // 商品卖点:商品广告词
	ProductImage    string `json:"product_image"`     // 图片信息
	TransportTypeId uint   `json:"transport_type_id"` // 运费模板
	// product_index
	ProductTags          string `json:"product_tags"`           // 商品标签
	ProductStateId       uint   `json:"product_state_id"`       // 商品状态
	ProductInventoryLock uint   `json:"product_inventory_lock"` // 冻结库存
	KindId               uint   `json:"kind_id"`                // 类型编号
	// 购物清单
	CartId             uint64  `json:"cart_id"`              // 购物车编号
	CartQuantity       float64 `json:"cart_quantity"`        // 购物数量
	SellerSpecifyPrice float64 `json:"seller_specify_price"` // 购买商品价格，用于供应商下单
	UnitRate           float64 `json:"unit_rate"`            // 单位转换关系
	CartSelect         bool    `json:"cart_select"`          // 是否选中 , @废弃
	//
	IsOos         bool    `json:"is_oos"`         // 超出配送区域
	IsOnSale      bool    `json:"is_on_sale"`     // 销售中
	ItemVoucher   float64 `json:"item_voucher"`   // 分配优惠券额度
	ItemReduction float64 `json:"item_reduction"` // 分配满减额度

	ProductAmount   float64 `json:"product_amount"`    // 商品原价总价
	MoneyItemAmount float64 `json:"money_item_amount"` // 单品优惠总价
	MoneyAmount     float64 `json:"money_amount"`      // 商品最终总价
	DiscountAmount  float64 `json:"discount_amount"`   // 优惠总额度
	PointsAmount    float64 `json:"points_amount"`     // 需要总积分
}

// 移动端装修Vo
type PageMobileVo struct {
	PageId         uint64 `json:"Id"          `      // 页面编号
	PageName       string `json:"PageTitle"        ` // 页面名称
	StoreId        uint   `json:"StoreId"         `  // 所属店铺
	UserId         uint   `json:"user_id"          ` // 所属用户
	SubsiteId      uint   `json:"subsite_id"       ` // 所属分站:0-总站
	PageBuildin    uint   `json:"page_buildin"     ` // 是否内置(BOOL):0-否;1-是
	PageType       uint   `json:"page_type"        ` // 类型(ENUM):1-WAP;2-PC;3-APP
	PageTpl        uint   `json:"page_tpl"         ` // 页面布局模板
	AppId          uint   `json:"AppId"           `  // 所属APP
	PageCode       string `json:"PageCode"        `  // 页面代码
	PageNav        string `json:"PageNav"         `  //
	PageConfig     string `json:"PageConfig"      `  //
	PageShareTitle string `json:"ShareTitle" `       //
	PageShareImage string `json:"ShareImg" `         //
	PageQrcode     string `json:"PageQRCode"      `  //
	PageIndex      bool   `json:"IsHome"       `     // 是否首页(BOOL):0-非首页;1-首页
	PageGb         bool   `json:"IsGb"          `    // 拼团首页(BOOL):0-非首页;1-首页
	PageActivity   bool   `json:"IsActivity"    `    // 活动首页(BOOL):0-非首页;1-首页
	PagePoint      bool   `json:"IsPoint"       `    // 积分首页(BOOL):0-非首页;1-首页
	PageGbs        bool   `json:"page_gbs"         ` // 团购首页(BOOL):0-非首页;1-首页
	PagePackage    bool   `json:"page_package"     ` // 组合套餐(BOOL):0-非首页;1-首页
	PagePfgb       bool   `json:"page_pfgb"        ` // 批发团购首页(BOOL):0-非首页;1-首页
	PageSns        bool   `json:"IsSns"         `    // 社区(BOOL):0-非首页;1-首页
	PageArticle    bool   `json:"IsArticle"     `    // 资讯(BOOL):0-非首页;1-首页
	PageZerobuy    bool   `json:"page_zerobuy"     ` // 零元购区(BOOL):0-否;1-是
	PageHigharea   bool   `json:"page_higharea"    ` // 高额返区(BOOL):0-否;1-是
	PageTaday      bool   `json:"page_taday"       ` // 今日爆款(BOOL):0-否;1-是
	PageEveryday   bool   `json:"page_everyday"    ` // 每日好店(BOOL):0-否;1-是
	PageSecondkill bool   `json:"SecondKill"  `      // 整点秒杀(BOOL):0-否;1-是
	PageSecondday  bool   `json:"page_secondday"   ` // 天天秒淘(BOOL):0-否;1-是
	PageRura       bool   `json:"page_rura"        ` // 设置土特产(BOOL):0-否;1-是
	PageLikeyou    bool   `json:"page_likeyou"     ` // 用户页banner(BOOL):0-否;1-是
	PageExchange   bool   `json:"page_exchange"    ` // 兑换专区(BOOL):0-否;1-是
	PageNew        bool   `json:"page_new"         ` // 新品首发(BOOL):0-否;1-是
	PageNewperson  bool   `json:"page_newperson"   ` // 新人优惠(BOOL):0-否;1-是
	PageUpgrade    bool   `json:"IsUpgrade"     `    // 升级VIP(BOOL):0-否;1-是
	PageMessage    bool   `json:"page_message"     ` // 信息发布(BOOL):0-否;1-是
	PageRelease    bool   `json:"IsRelease"       `  // 是否发布
}

// PC端装修
type PageModuleVo struct {
	PmId       int         `json:"pm_id"         `
	PmName     string      `json:"pm_name"       ` // 模块名称
	PageId     int64       `json:"page_id"       ` // 页面ID
	UserId     int         `json:"user_id"       ` // 所属用户
	PmColor    string      `json:"pm_color"      ` // 颜色
	PmType     string      `json:"pm_type"       ` // 所在页面
	ModuleId   string      `json:"module_id"     ` // 模版
	PmUtime    *gtime.Time `json:"pm_utime"      ` // 更新时间
	PmOrder    int         `json:"pm_order"      ` // 排序
	PmEnable   bool        `json:"pm_enable"     ` // 是否显示
	PmHtml     string      `json:"pm_html"       ` // 模块html代码
	PmJson     g.Map       `json:"pm_json"       ` // 模块JSON代码 (JSON)
	SubsiteId  int         `json:"subsite_id"    ` // 所属分站Id:0-总站
	PmPosition string      `json:"pm_position"   ` // column_left:content_top
}

// PC端装修
type PageModuleVoOutput struct {
	Items   []*PageModuleVo `json:"items"    `
	Page    int             `json:"page"`    // 分页号码
	Total   int             `json:"total"`   // 总页数
	Records int             `json:"records"` // 数据总数
	Size    int             `json:"size"`    // 单页数量
}

type ProductCommentListInput struct {
	ml.BaseList
	Where do.ProductComment // 查询条件
}

type ProductCommentListOutput = ml.Pagination[*entity.ProductComment]

type ProductCommentListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
