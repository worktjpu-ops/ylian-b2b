// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCommentTag is the golang structure of table pt_product_comment_tag for DAO operations like Where/Data.
type ProductCommentTag struct {
	g.Meta     `orm:"table:pt_product_comment_tag, do:true"`
	TagId      interface{} // 标签编码
	TagTitle   interface{} // 标签标题
	TagSort    interface{} // 配置排序:从小到大
	TagEnable  interface{} // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin interface{} // 系统内置(BOOL):1-是; 0-否
}
