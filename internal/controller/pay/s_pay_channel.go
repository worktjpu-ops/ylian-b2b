package pay

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/api/pay"
)

var (
	SellerPayChannels = cSellerPayChannels{}
)

type cSellerPayChannels struct{}

func (c *cSellerPayChannels) Index(ctx context.Context, _ *pay.SellerPayChannelReq) (res *pay.SellerPayChannelRes, err error) {
	r := g.RequestFromCtx(ctx)
	r.Response.RedirectTo(`https://oss-ylzn-tst.oss-cn-shenzhen.aliyuncs.com/public/docs/%E9%A2%96%E9%93%BE%E6%94%AF%E4%BB%98%E5%95%86%E6%88%B7%E7%94%B3%E8%AF%B7%E8%B5%84%E6%96%99%E6%94%B6%E9%9B%86%E8%A1%A8.doc`)
	return
}
