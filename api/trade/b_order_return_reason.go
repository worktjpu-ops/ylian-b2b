package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
)

type BuyerOrderReturnReasonListReq struct {
	g.Meta `path:"/trade/orderReturnReason/list" tags:"退货原因表" method:"get" summary:"退货原因表列表接口" auth:"res:BuyerOrderReturn:r"`
}

type BuyerOrderReturnReasonListRes []*entity.OrderReturnReason
