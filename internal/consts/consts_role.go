package consts

// 登录账号角色类型
const (
	RoleUser          = 1 << iota // 普通用户
	RoleBuyer                     // 买家
	RoleChain                     // 门店
	RoleSeller                    // 卖家
	RoleSellerAdmin               // 买家管理
	RolePlatformAdmin             // 平台
)

// 客户端平台
const (
	ClientPlatformH5                        = "h5"
	ClientPlatformApp                       = "app"
	ClientPlatformMpAlipay                  = "mp-alipay"
	ClientPlatformMpBaidu                   = "mp-baidu"
	ClientPlatformMpJd                      = "mp-jd"
	ClientPlatformMpKuaishou                = "mp-kuaishou"
	ClientPlatformMpLark                    = "mp-lark"
	Client_PLATFORM_MP_QQ                   = "mp-qq"
	Client_PLATFORM_MP_TOUTIAO              = "mp-toutiao"
	Client_PLATFORM_MP_WEIXIN               = "mp-weixin"
	Client_PLATFORM_QUICKAPP_WEBVIEW        = "quickapp-webview"
	Client_PLATFORM_QUICKAPP_WEBVIEW_HUAWEI = "quickapp-webview-huawei"
	Client_PLATFORM_QUICKAPP_WEBVIEW_UNION  = "quickapp-webview-union"
)
