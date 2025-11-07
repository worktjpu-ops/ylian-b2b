package entity

// ExpressBase is the golang structure for table express_base.
type ExpressBase struct {
	ExpressId        uint   `json:"express_id"         ` // 快递编号
	ExpressName      string `json:"express_name"       ` // 快递名称
	ExpressPinyin    string `json:"express_pinyin"     ` // 快递编码
	ExpressPinyin100 string `json:"express_pinyin_100" ` // 快递公司100
	ExpressSite      string `json:"express_site"       ` // 快递官网
	ExpressIsFav     bool   `json:"express_is_fav"     ` // 是否常用
	ExpressOrder     uint   `json:"express_order"      ` // 快递排序:越小越靠前
	ExpressEnable    bool   `json:"express_enable"     ` // 启用状态(BOOL):0-禁用;1-启用
}
