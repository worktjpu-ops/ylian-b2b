package shop

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ---------------------------------------------------------------------------------------------------------------------
// 分享码
// ---------------------------------------------------------------------------------------------------------------------

type BuyerShareCodeReq struct {
	g.Meta `path:"/share" tags:"分享码" method:"get" summary:"分享码请求接口" auth:"unauthorized"`

	Code string `json:"code"      v:"required#请输入分享码"` // 采购模板名称
}

type BuyerShareCodeRes struct{}
