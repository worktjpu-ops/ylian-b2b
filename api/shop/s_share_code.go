package shop

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ---------------------------------------------------------------------------------------------------------------------
// 分享码生成
// ---------------------------------------------------------------------------------------------------------------------

type SellerShareCodeAddReq struct {
	g.Meta `path:"/shop/share/code" tags:"分享码" method:"post" summary:"分享码生成接口" auth:"res:SelleShareCode:c"`
}

type SellerShareCodeAddRes struct {
	ShareLink interface{} `json:"share_link"   dc:"店铺分享链接"`
}
