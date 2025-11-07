package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserInfo is the golang structure of table account_user_info for DAO operations like Where/Data.
type UserInfo struct {
	g.Meta               `orm:"table:account_user_info, do:true"`
	UserId               interface{} // 用户编号
	UserAccount          interface{} // 用户账号
	UserNickname         interface{} // 用户昵称
	UserAvatar           interface{} // 用户头像
	UserState            interface{} // 状态(ENUM):0-锁定;1-已激活;2-未激活;
	UserMobile           interface{} // 手机号码(mobile)
	UserIntl             interface{} // 国家编码
	UserGender           interface{} // 性别(ENUM):0-保密;1-男;  2-女;
	UserBirthday         *gtime.Time // 生日(DATE)
	UserEmail            interface{} // 用户邮箱(email)
	UserLevelId          interface{} // 等级编号
	UserRealname         interface{} // 真实姓名
	UserIdcard           interface{} // 身份证
	UserIdcardImages     interface{} // 身份证图片(DTO)
	UserIsAuthentication interface{} // 认证状态(ENUM):0-未认证;1-待审核;2-认证通过;3-认证失败
	TagIds               interface{} // 用户标签(DOT)
	UserFrom             interface{} // 用户来源(ENUM):2310-其它;2311-pc;2312-H5;2313-APP;2314-小程序;2315-公众号
	UserNew              interface{} // 新人标识(BOOL):0-不是;1-是
	UserType             interface{} // 用户类型
}

type UserInfoListInput struct {
	ml.BaseList
	Where UserInfo // 查询条件
}

type UserInfoListOutput struct {
	Items   []*entity.UserInfo // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type UserInfoListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
