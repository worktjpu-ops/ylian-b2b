// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductReleaseScope is the golang structure of table pt_product_release_scope for DAO operations like Where/Data.
type ProductReleaseScope struct {
	g.Meta      `orm:"table:pt_product_release_scope, do:true"`
	ItemScopeId interface{} // 商品sku发布范围编号
	StoreId     interface{} // 供应商编号
	ItemId      interface{} // 商品SKU编号
	ProductId   interface{} // 商品S编号
	ScopeOpt    interface{} // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	ScopeObj    interface{} // 可见范围对象：tag 标签；store 店铺
	ScopeVal    interface{} // 可见范围对象值
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

type ProductReleaseScopeListInput struct {
	ml.BaseList
	Where ProductReleaseScope // 查询条件
}

type ProductReleaseScopeListOutput struct {
	Items   []*entity.ProductReleaseScope // 列表
	Page    int                           // 分页号码
	Total   int                           // 总页数
	Records int                           // 数据总数
	Size    int                           // 单页数量
}
