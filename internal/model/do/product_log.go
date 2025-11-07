package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductLog is the golang structure of table pt_product_log for DAO operations like Where/Data.
type ProductLog struct {
	g.Meta            `orm:"table:pt_product_log, do:true"`
	ProductId         interface{} // 产品编号
	ProductStateId    interface{} // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductStatePreId interface{} // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductRemark     interface{} // 操作备注
	OperateUserId     interface{} // 操作人
	CreateTime        *gtime.Time // 编辑时间
}

type ProductLogListInput struct {
	ml.BaseList
	Where ProductLog // 查询条件
}

type ProductLogListOutput struct {
	Items   []*entity.ProductLog // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}

type ProductLogListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
