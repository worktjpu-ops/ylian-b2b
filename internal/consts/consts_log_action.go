package consts

// logAct 操作动作
const (
	LogActAdd    = "add"    // 新建记录或实体
	LogActRead   = "read"   // 访问数据，包括查看
	LogActEdit   = "edit"   // 修改已有数据
	LogActDel    = "del"    // 删除数据
	LogActSearch = "search" // 查询或筛选特定数据

	LogActLogin        = "login"        // 尝试登录（成功或失败）
	LogActLogout       = "logout"       // 退出系统
	LogActRegister     = "register"     // 注册用户
	LogActAuthenticate = "authenticate" // 验证用户身份，如二次验证
	LogActAuthorize    = "authorize"    // 检查权限或授予权限

	LogActUpload   = "upload"   // 上传文件或资源
	LogActDownload = "download" // 下载文件或资源
	LogActImport   = "import"   // 导入数据
	LogActExport   = "export"   // 导出数据
	LogActPrint    = "print"    // 打印数据

	LogActAudit   = "audit"   // 人工或系统审查特定记录或活动。
	LogActRestore = "restore" // 作废，还原数据
	LogActPurge   = "purge"   // 删除

	LogActEnable  = "enable"  // 启动功能或配置
	LogActDisable = "disable" // 关闭功能或配置
)

const (
	LogActMsgAdd    = "新增"
	LogActMsgRead   = "查看"
	LogActMsgEdit   = "编辑"
	LogActMsgDel    = "删除"
	LogActMsgSearch = "查询"

	LogActMsgLogin        = "登录"
	LogActMsgLogout       = "登出"
	LogActMsgRegister     = "注册"
	LogActMsgAuthenticate = "二次验证"
	LogActMsgAuthorize    = "检查权限"

	LogActMsgUpload   = "上传"
	LogActMsgDownload = "下载"
	LogActMsgImport   = "导入"
	LogActMsgExport   = "导出"
	LogActMsgPrint    = "打印"

	LogActMsgAudit   = "审核"
	LogActMsgRestore = "作废"
	LogActMsgPurge   = "清理"

	LogActMsgEnable  = "启用"
	LogActMsgDisable = "禁用"
)

// logObj 操作对象
const (
	LogObjStock                = "stock"                  // 库存
	LogObjPurchaseOrder        = "purchase_order"         // 采购订单
	LogObjPurchaseReturnOrder  = "purchase_return_order"  // 采购订单退单
	LogObjPurchaseOrderPayment = "purchase_order_payment" // 采购订单支付记录
	LogObjStoreBank            = "store_bank"             // 店铺账户
	LogObjYopMerchant          = "yop_merchant"           // 易宝商户
	LogObjWithdraw             = "withdraw"               // 提现
	LogObjStore                = "store"                  // 店铺
)

var (
	LogAct2Msg = map[string]string{
		LogActAdd:          LogActMsgAdd,
		LogActRead:         LogActMsgRead,
		LogActEdit:         LogActMsgEdit,
		LogActDel:          LogActMsgDel,
		LogActSearch:       LogActMsgSearch,
		LogActLogin:        LogActMsgLogin,
		LogActLogout:       LogActMsgLogout,
		LogActRegister:     LogActMsgRegister,
		LogActAuthenticate: LogActMsgAuthenticate,
		LogActAuthorize:    LogActMsgAuthorize,
		LogActUpload:       LogActMsgUpload,
		LogActDownload:     LogActMsgDownload,
		LogActImport:       LogActMsgImport,
		LogActExport:       LogActMsgExport,
		LogActPrint:        LogActMsgPrint,
		LogActAudit:        LogActMsgAudit,
		LogActRestore:      LogActMsgRestore,
		LogActPurge:        LogActMsgPurge,
		LogActEnable:       LogActMsgEnable,
		LogActDisable:      LogActMsgDisable,
	}
)
