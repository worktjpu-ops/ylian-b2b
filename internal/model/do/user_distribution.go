package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserDistribution is the golang structure of table account_user_distribution for DAO operations like Where/Data.
type UserDistribution struct {
	g.Meta             `orm:"table:account_user_distribution, do:true"`
	UserId             interface{} // 用户编号
	UserParentId       interface{} // 上级用户编号
	UserPartnerId      interface{} // 所属城市合伙人
	UserTeamCount      interface{} // 团队人数
	UserProvinceTeamId interface{} // 所属省公司
	UserCityTeamId     interface{} // 所属市公司
	UserCountyTeamId   interface{} // 所属区公司
	RoleLevelId        interface{} // 角色等级
	UccId              interface{} // 渠道编号
	ActivityId         interface{} // 活动编号
	UserTime           interface{} // 注册时间
	UserFansNum        interface{} // 粉丝数量:冗余
	UserIsSp           interface{} // 服务商(BOOL):0-否;1-是;
	UserIsDa           interface{} // 区代理(BOOL):0-否;1-是为区Id;
	UserIsCa           interface{} // 市代理(BOOL):0-否;1-是为市Id;
	UserIsPa           interface{} // 省代理(BOOL):0-否;1-是为省Id;
	UserIsPt           interface{} // 城市合伙人(BOOL):0-否;1-是;
	UserActive         interface{} // 是否有效(BOOL):0-未生效;1-有效
	UserVoucherIds     interface{} // 分销优惠券
}

type UserDistributionListInput struct {
	ml.BaseList
	Where UserDistribution // 查询条件
}

type UserDistributionListOutput struct {
	Items   []*entity.UserDistribution // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}

type UserDistributionListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
