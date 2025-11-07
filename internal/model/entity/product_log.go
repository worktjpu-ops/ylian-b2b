package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductLog is the golang structure for table product_log.
type ProductLog struct {
	ProductId         uint64      `json:"product_id"           ` // 产品编号
	ProductStateId    uint        `json:"product_state_id"     ` // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductStatePreId uint        `json:"product_state_pre_id" ` // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductRemark     string      `json:"product_remark"       ` // 操作备注
	OperateUserId     uint        `json:"operate_user_id"      ` // 操作人
	CreateTime        *gtime.Time `json:"create_time"          ` // 编辑时间
}
