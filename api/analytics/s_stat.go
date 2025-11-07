package analytics

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 订单状态统计
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderStateStatReq struct {
	g.Meta `path:"/analytics/order/state/stat" tags:"统计" method:"get" summary:"订单状态统计" auth:"res:SellerStat:r"`

	StatScope []string `json:"stat_scope" v:"in:all,state,expired,return"`
}

type SellerOrderStateStatRes model.SellerOrderStateStat
