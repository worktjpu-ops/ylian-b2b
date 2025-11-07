package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserBindConnect is the golang structure of table account_user_bind_connect for DAO operations like Where/Data.
type UserBindConnect struct {
	g.Meta       `orm:"table:account_user_bind_connect, do:true"`
	BindId       interface{} // 绑定标记
	BindType     interface{} // 绑定类型(EMUN):1-mobile;  2-email;   13-weixin公众号
	UserId       interface{} // 用户编号
	BindTime     *gtime.Time // 绑定时间
	BindNickname interface{} // 用户名称
	BindIcon     interface{} // 用户图标
	BindOpenid   interface{} // 访问编号
	BindUnionid  interface{} // unionid
	BindActive   interface{} // 是否激活(BOOL):0-未激活;1-激活
	DeletedAt    *gtime.Time // 是否删除：0 未删除；1 删除
	UserType     interface{} // 用户类型
}

type UserBindConnectListInput struct {
	ml.BaseList
	Where UserBindConnect // 查询条件
}

type UserBindConnectListOutput = ml.Pagination[*entity.UserBindConnect] // 单页数量

type UserBindConnectListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
