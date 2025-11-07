package valid

import "github.com/gogf/gf/v2/util/gvalid"

func Init() {
	// 搜索框
	gvalid.RegisterRule("y_search", RuleSearch)
	// 商品名称
	gvalid.RegisterRule("y_product_name", RuleProductName)
	// 商品简称
	gvalid.RegisterRule("y_sku_short", RuleSkuShort)
	gvalid.RegisterRule("y_sku_number", RuleSkuNumber)
	gvalid.RegisterRule("y_sku_barcode", RuleSkuBarcode)
	gvalid.RegisterRule("y_unit_name", RuleUnitName)
	// 店铺名称
	gvalid.RegisterRule("y_store_name", RuleStoreName)
	// 采购清单模板名称
	gvalid.RegisterRule("y_cart_tpl_name", RuleTplName)
	// 商品分组名称
	gvalid.RegisterRule("y_group_name", RuleGroupName)
	// 商品分类名称
	gvalid.RegisterRule("y_category_name", RuleCategoryName)
	// 权益卡名称
	gvalid.RegisterRule("y_activity_name", RuleActivityName)
	// 一般输入
	gvalid.RegisterRule("y_string", RuleComString)

	// 一般输入
	gvalid.RegisterRule("y_password", RulePWDString)
	// 一般输入
	gvalid.RegisterRule("y_pay_pwd", RulePayPwd)

	gvalid.RegisterRule("y_max_len", MaxLen)

	// 店铺名称
	gvalid.RegisterRule("y_customer_name", RuleCustomerName)

	// 标签名称
	gvalid.RegisterRule("y_tag_name", RuleTagName)

	gvalid.RegisterRule("y_spec_key", RuleSpecKey)
	gvalid.RegisterRule("y_spec_val", RuleSpecVal)
	gvalid.RegisterRule("y_remark", RuleRemark)
	gvalid.RegisterRule("y_message", RuleMessage)
}
