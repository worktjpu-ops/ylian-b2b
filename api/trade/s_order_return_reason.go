package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
)

type OrderReturnReasonListReq struct {
	g.Meta `path:"/trade/orderReturnReason/list" tags:"退货原因表" method:"get" summary:"退货原因表列表接口" auth:"res:SellerOrderReturn:r"`
}

type OrderReturnReasonListRes []*entity.OrderReturnReason
