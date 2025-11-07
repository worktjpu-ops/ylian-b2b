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

// ActivityBase is the golang structure of table marketing_activity_base for DAO operations like Where/Data.
type ActivityBase struct {
	g.Meta             `orm:"table:marketing_activity_base, do:true"`
	ActId              interface{} // 权益卡编号
	StoreId            interface{} // 发放人店铺编号
	UserId             interface{} // 发放人
	ActName            interface{} // 活动名称
	ActState           interface{} // 活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭
	ActTypeId          interface{} // 权益类型: 1001 会员价；1002 打折；1003 包邮
	ActRule            interface{} // 活动规则(JSON):不检索
	ActValidityType    interface{} // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	ActValidityRule    interface{} // 卡有效期规则
	ActStartAt         *gtime.Time // 活动开始时间，用于检索
	ActEndAt           *gtime.Time // 活动结束时间，用于检索
	ActReceiveType     interface{} // 领取类型：GetIt 直接领取；Pay 付费领取；Condition 满足条件领取
	ActReceiveRule     interface{} // 领取规则：{}
	ActReceiveLimit    interface{} // 领取限制，用于检索：-1 不限次数，>0 限制次数
	ActOverdueDisposal interface{} // 过期处置：NoEnjoy 无法享受该权益卡；
	ActBackColor       interface{} // 活动背景色
	ActBackImage       interface{} // 活动背图片
	ActRemark          interface{} // 活动须知
	ActSetting         interface{} // 激活设置
	ActProtocolConfirm interface{} // 协议确认
	CustomSrvPhone     interface{} // 客服电话
	CreatedAt          *gtime.Time //
	UpdatedAt          *gtime.Time //
}

type ActivityBaseListInput struct {
	ml.BaseList
	Where ActivityBase // 查询条件
}

type ActivityBaseListOutput struct {
	Items   []*entity.ActivityBase // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}
