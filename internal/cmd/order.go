package cmd

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
)

type (
	cOrder struct {
		g.Meta `name:"order" brief:"order tools"`
	}
	cOrderOutput struct{}
)

type cOrderSettlementInput struct {
	g.Meta  `name:"settlement" brief:"settlement by order"`
	OrderId string `v:"required" name:"OrderId" brief:"need settlement order id"`
}

// Settlement 手动分账， 如果是多笔订单一起支付，会一起被分账
func (c *cOrder) Settlement(ctx context.Context, in cOrderSettlementInput) (_ *cOrderOutput, err error) {
	// todo 开源版本不支持
	return nil, nil
}

func init() {
	_ = Main.AddObject(&cOrder{})
}
