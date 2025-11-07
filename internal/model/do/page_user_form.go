package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// PageUserForm is the golang structure of table sys_page_user_form for DAO operations like Where/Data.
type PageUserForm struct {
	g.Meta           `orm:"table:sys_page_user_form, do:true"`
	UserFormId       interface{} // 页面编号
	PageId           interface{} // 所属店铺
	UserId           interface{} // 所属用户
	UserNickname     interface{} // 用户昵称
	UserFormData     interface{} // 提交数据
	FormQuestionData interface{} // 表单数据
	UserFormTime     *gtime.Time // 提交时间
	StoreId          interface{} // 商家编号
}

type PageUserFormListInput struct {
	ml.BaseList
	Where PageUserForm // 查询条件
}

type PageUserFormListOutput struct {
	Items   []*entity.PageUserForm // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type PageUserFormListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
