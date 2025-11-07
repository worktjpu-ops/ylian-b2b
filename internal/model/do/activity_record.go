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

// ActivityRecord is the golang structure of table marketing_activity_record for DAO operations like Where/Data.
type ActivityRecord struct {
	g.Meta          `orm:"table:marketing_activity_record, do:true"`
	ActRecordId     interface{} // 领卡记录编号
	ActId           interface{} // 权益卡编号
	ActName         interface{} // 权益卡名称
	StoreId         interface{} // 发放人店铺编号
	UserId          interface{} // 发放人
	BuyerStoreId    interface{} // 申请人店铺编号
	BuyerId         interface{} // 申请人
	State           interface{} // 活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭
	ActValidityType interface{} // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	ActEndAt        *gtime.Time // 活动结束时间，用于检索
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}

type ActivityRecordListInput struct {
	ml.BaseList
	Where ActivityRecord // 查询条件
}

type ActivityRecordListOutput struct {
	Items   []*entity.ActivityRecord // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}
