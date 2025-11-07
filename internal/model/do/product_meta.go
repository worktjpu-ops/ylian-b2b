package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductMeta is the golang structure of table pt_product_meta for DAO operations like Where/Data.
type ProductMeta struct {
	g.Meta       `orm:"table:pt_product_meta, do:true"`
	MetaId       interface{} // Meta id:data_id-meta_key
	DataId       interface{} // product_id
	MetaKey      interface{} // 键
	MetaValue    interface{} // 值
	MetaDatatype interface{} // 数据类型
}

type ProductMetaListInput struct {
	ml.BaseList
	Where ProductMeta // 查询条件
}

type ProductMetaListOutput struct {
	Items   []*entity.ProductMeta // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type ProductMetaListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
