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

// ActivityApply is the golang structure of table marketing_activity_apply for DAO operations like Where/Data.
type ActivityApply struct {
	g.Meta       `orm:"table:marketing_activity_apply, do:true"`
	ActApplyId   interface{} // 申请记录编号
	ActId        interface{} // 权益卡编号
	ActName      interface{} // 权益卡名称
	BuyerStoreId interface{} // 申请人店铺编号
	BuyerId      interface{} // 申请人
	StoreId      interface{} // 发放人店铺编号
	Phone        interface{} // 手机号
	Sex          interface{} // 性别
	Birthday     interface{} // 生日
	Address      interface{} // 地址
	Wxchat       interface{} // 微信号
	ApplyState   interface{} // 申请状态(ENUM):1-申请中;2-已同意;3-已驳回;
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
type ActivityApplyListInput struct {
	ml.BaseList
	Where ActivityApply // 查询条件
}

type ActivityApplyListOutput struct {
	Items   []*entity.ActivityApply // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}
