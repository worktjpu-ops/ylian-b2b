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

// OrderNote is the golang structure of table trade_order_note for DAO operations like Where/Data.
type OrderNote struct {
	g.Meta      `orm:"table:trade_order_note, do:true"`
	Id          interface{} // 发货地址编号
	ObjId       interface{} // 对象编号
	StoreId     interface{} // 店铺编号
	UserId      interface{} // 用户编号
	UserAccount interface{} // 用户账号
	Note        interface{} // 备注留言
	NoteType    interface{} // 类型： b_note:买家留言，s_note:卖家备注
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

type OrderNoteListInput struct {
	ml.BaseList
	Where OrderNote // 查询条件
}

type OrderNoteListOutput struct {
	Items   []*entity.OrderNote // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}
