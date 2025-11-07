package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserResource is the golang structure of table pay_user_resource for DAO operations like Where/Data.
type UserResource struct {
	g.Meta                 `orm:"table:pay_user_resource, do:true"`
	UserId                 interface{} // 用户编号
	CurrencyId             interface{} // 货币编号
	CurrencySymbolLeft     interface{} // 左符号
	UserMoney              interface{} // 用户资金
	UserMoneyFrozen        interface{} // 冻结资金:待结算余额
	UserRechargeCard       interface{} // 充值卡余额
	UserRechargeCardFrozen interface{} // 冻结充值卡:待结算
	UserPoints             interface{} // 积分
	UserPointsFrozen       interface{} // 冻结积分
	UserExp                interface{} // 平台总经验
	UserCredit             interface{} // 可用信用
	UserCreditFrozen       interface{} // 冻结额度
	UserCreditUsed         interface{} // 使用信用
	UserCreditTotal        interface{} // 信用额度
	UserMargin             interface{} // 保证金
	UserRedpack            interface{} // 红包额度
	UserRedpackFrozen      interface{} // 红包冻结额度
	UserSp                 interface{} // 积分2
	UserSpFrozen           interface{} // 冻结积分2
	Version                interface{} // 乐观锁
}

type UserResourceListInput struct {
	ml.BaseList
	Where UserResource // 查询条件
}

type UserResourceListOutput struct {
	Items   []*entity.UserResource // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type UserResourceListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
