package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductValidPeriod is the golang structure of table pt_product_valid_period for DAO operations like Where/Data.
type ProductValidPeriod struct {
	g.Meta                      `orm:"table:pt_product_valid_period, do:true"`
	ProductId                   interface{} // 产品编号
	ProductValidPeriod          interface{} // 有效期:1001-长期有效;1002-自定义有效期;1003-购买起有效时长年单位
	ProductValidityStart        interface{} // 开始时间
	ProductValidityEnd          interface{} // 失效时间
	ProductValidityDuration     interface{} // 有效时长单位为天
	ProductValidType            interface{} // 服务类型(ENUM):1001-到店服务;1002-上门服务
	ProductServiceDateFlag      interface{} // 填写预约日期(BOOL):0-否;1-是
	ProductServiceContactorFlag interface{} // 填写联系人(BOOL):0-否;1-是
	ProductValidRefundFlag      interface{} // 支持过期退款(BOOL):0-否;1-是
}

type ProductValidPeriodListInput struct {
	ml.BaseList
	Where ProductValidPeriod // 查询条件
}

type ProductValidPeriodListOutput struct {
	Items   []*entity.ProductValidPeriod // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}

type ProductValidPeriodListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
