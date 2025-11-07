package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DistributionGeneratedCommission is the golang structure of table trade_distribution_generated_commission for DAO operations like Where/Data.
type DistributionGeneratedCommission struct {
	g.Meta       `orm:"table:trade_distribution_generated_commission, do:true"`
	UgcId        interface{} // 贡献佣金编号:user_id + '-' + level
	UserId       interface{} // 推广粉丝
	UserParentId interface{} // 上级推广员编号
	UgcLevel     interface{} // 推广层级: 1父  ,2祖父, 记录不变，如果关系更变，则增加其它记录
	UgcAmount    interface{} // 产生佣金
	UgcNum       interface{} // 订单数量
	UserTime     interface{} // 注册时间
}

type DistributionGeneratedCommissionListInput struct {
	ml.BaseList
	Where DistributionGeneratedCommission // 查询条件
}

type DistributionGeneratedCommissionListOutput struct {
	Items   []*entity.DistributionGeneratedCommission // 列表
	Page    int                                       // 分页号码
	Total   int                                       // 总页数
	Records int                                       // 数据总数
	Size    int                                       // 单页数量
}

type DistributionGeneratedCommissionListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
