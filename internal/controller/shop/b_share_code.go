package shop

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/service"
)

var (
	BuyerShareCode = cBuyerShareCode{}
)

type cBuyerShareCode struct{}

// Access 访问分享码
func (c *cBuyerShareCode) Access(ctx context.Context, req *shop.BuyerShareCodeReq) (res *shop.BuyerShareCodeRes, err error) {

	storeId, errSrv := service.StoreShareCode().Access(
		ctx,
		service.BizCtx().GetUserId(ctx),
		service.BizCtx().GetStoreId(ctx),
		req.Code,
	)

	if errSrv != nil {
		g.Log().Error(ctx, errSrv)
	}
	r := g.RequestFromCtx(ctx)

	path := fmt.Sprintf("%s://%s/#/pages/store/store?code=%s&storeId=%d", r.GetSchema(), r.Host, req.Code, storeId)

	r.Response.ClearBuffer()
	r.Response.RedirectTo(path)
	r.Exit()
	return &shop.BuyerShareCodeRes{}, nil
}
