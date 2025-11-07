package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type AdminIndexWithdrawReq struct {
	g.Meta `path:"/pay/withdrawal" tags:"提现管理" method:"get" summary:"提现管理列表"    auth:"res:YlFinance:r"`
	ml.BaseList
	StartTime *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"request_time" where:"GE"`
	EndTime   *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误" field:"request_time" where:"LE"`
	Search    string      `json:"search"     v:"y_search"` // 搜索
}

type AdminIndexWithdrawRes model.ConsumeWithdrawListOutput

type AdminAuditWithdrawReq struct {
	g.Meta         `path:"/pay/withdrawal/{withdraw_id}/audit" tags:"提现管理" method:"post" summary:"审核提现"   auth:"res:YlFinance:u"`
	WithdrawId     int64  `json:"withdraw_id" v:"required#提现记录ID不能为空" dc:"提现 ID"`
	State          int    `json:"state" v:"required|in:20,30#审核动作不能为空"`
	ReceiveType    string `json:"receive_type" v:"required-if:state,20|in:REAL_TIME,TWO_HOUR,NEXT_DAY#提现方式不能为空" dc:"提现方式"`
	OperatorRemark string `json:"operator_remark" v:"required-if:state,30#操作备注不能为空" dc:"操作备注"`
}

type AdminAuditWithdrawRes struct {
}

type AdminShowWithdrawBalanceReq struct {
	g.Meta `path:"/pay/withdrawal_balance" tags:"提现管理" method:"get" summary:"获取店铺余额"  auth:"res:YlFinance:r"`
}

type AdminShowWithdrawBalanceRes struct {
	YopBalance    float64 `json:"yop_balance"`
	WechatBalance float64 `json:"wechat_balance"`
}
