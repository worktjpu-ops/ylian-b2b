package content

import (
	"github.com/gogf/gf/v2/frame/g"
)

// YlContentManageGetByKeyReq 内容管理配置，通过key请求
type YlContentManageGetByKeyReq struct {
	g.Meta `path:"/manage/content/contentManage/getByKey" tags:"内容管理" method:"get" summary:"内容管理按照key查询接口"    auth:"res:YlContent:r"`

	ConfigKey string `json:"config_key"  dc:"协议内容的key"`
}

type YlContentManageGetByKeyRes struct {
	ConfigKey   string `json:"config_key"  dc:"协议内容的key"`
	ConfigTitle string `json:"config_title"  dc:"协议名称"`
	ConfigValue string `json:"config_value"` // 协议内容
}

// YlContentManageSetByKeyReq 内容管理配置，通过key请求
type YlContentManageSetByKeyReq struct {
	g.Meta `path:"/manage/content/contentManage/setByKey" tags:"内容管理" method:"post" summary:"内容管理按照key值更新编辑接口" auth:"res:YlContent:c"`

	ConfigKey   string `json:"config_key"  dc:"协议内容的key"`
	ConfigValue string `json:"config_value"` // 协议内容
}

type YlContentManageSetByKeyRes struct {
	ConfigKey   string `json:"config_key"  dc:"协议内容的key"`
	ConfigValue string `json:"config_value"` // 协议内容
}
