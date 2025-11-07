package sys

import (
	"github.com/gogf/gf/v2/frame/g"
)

// =========================== 用户端使用 =============================
type ConfigInfoReq struct {
	g.Meta        `path:"/front/sys/config/info" tags:"配置管理" method:"get" summary:"站点配置信息" auth:"unauthorized"`
	SourceUccCode string `json:"source_ucc_code"`
}

type ConfigInfoRes map[string]interface{}

type ConfigPublicKeyReq struct {
	g.Meta `path:"/front/sys/config/publicKey" tags:"配置管理" method:"get" summary:"加密公钥" auth:"unauthorized"`
}

type ConfigPublicKeyRes struct {
	PublicKey string `json:"public_key"        `
}

type GetPcHelpReq struct {
	g.Meta `path:"/front/sys/config/getPcHelp" tags:"站点帮助" method:"get" summary:"站点帮助"`
}

type GetPcHelpRes struct {
	PagePcHelp string `json:"page_pc_help"  `
}
type SavePcHelpReq struct {
	g.Meta `path:"/manage/sys/config/savePcHelp" tags:"站点帮助" method:"post" summary:"站点帮助"`
	PcHelp string `json:"pc_help"  `
}

type SavePcHelpRes struct {
}
