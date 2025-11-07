package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/utility/core/ml"
)

type AdminConsumeRecordReq struct {
	g.Meta `path:"/pay/consume/records" tags:"资金记录" method:"get" summary:"资金记录表接口"   auth:"res:YlFinance:r"`
	ml.BaseList
	StartTime   *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	EndTime     *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	OrderId     string      `json:"order_id" field:"order_id" where:"LIKE"`
	TradeTypeId *uint       `json:"trade_type_id" field:"trade_type_id"`
}

type AdminConsumeRecordRes do.ConsumeRecordListOutput
