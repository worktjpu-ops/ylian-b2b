package consts

// 信息代码	信息内容描述	原因及建议处理方式
// 200	查询成功	查询成功
// 400	参数权限问题	数据不完整，找不到对应公司，非法IP，请申请授权，不支持此快递公司，单号问题等
// 500	查询无结果，请隔段时间再查	表示查询失败，去快递公司没获取有效数据
// 501	服务器错误	快递100的服务器出现间歇或临时性异常，有时如果因为不按规范提交请求，比如快递公司参数没有按照文档规定填写等，也会报此错误
// 502	服务器繁忙	快递100的服务器出现间歇或临时性异常，请联系快递100排查原因
// 503	验证签名失败	请检查加密方式，param + key + customer 的顺序进行MD5加密，加密后字符串转大写
// 601	没该功能权限	没有可用单量或没有开启权限
// 地图轨迹查询returnCode
const (
	Kd100ReturnCodeQuerySuccess      = "200"
	Kd100ReturnCodeQueryParamError   = "400"
	Kd100ReturnCodeQueryNoResult     = "500"
	Kd100ReturnCodeQueryServerError  = "501"
	Kd100ReturnCodeQueryServerBusy   = "502"
	Kd100ReturnCodeQuerySignError    = "503"
	Kd100ReturnCodeQueryNoPermission = "601"
)

// returnCode	massage	描述
// 200	提交成功	订阅提交成功
// 400	无法解析	出发地目的地无法解析或下单时间无法解析
// 500	服务器错误	快递100的服务器出理间隙或临时性异常，有时如果因为不按规范提交请求，比如快递公司参数写错等，也会报此错误
// 501	重复订阅	此单已经订阅成功且目前还在跟踪过程中。若要提交多次订阅，请在收到单号的status=abort或shutdown后隔半小时再提交订阅
// 502	提交内容含有敏感关键字，被安全防护拦截	回调地址、提交内容包含敏感词，请联系快递100工作人员
// 600	您不是合法的订阅者（即授权Key出错）	账号无可用单量，需要充值
// 601	POLL: KEY 已过期	账号无可用单量，需要充值
// 700	不支持的快递公司	拒绝订阅的快递公司，检查快递公司编码是否有误
// 701	订阅方的订阅数据存在错误（如不支持的快递公司、单号为空、单号超长等）或错误的回调地址	请检查快递公司编码、对照技术文档检查参数、在后台调试工具测试回调地址
// 702	POLL:识别不到该单号对应的快递公司	快递公司编码错误或者无可用单量，需要充值
// 地图轨迹订阅returnCode
const (
	Kd100ReturnCodeSubscribeSuccess      = "200"
	Kd100ReturnCodeSubscribeParamError   = "400"
	Kd100ReturnCodeSubscribeServerError  = "500"
	Kd100ReturnCodeSubscribeRepeat       = "501"
	Kd100ReturnCodeSubscribeSensitive    = "502"
	Kd100ReturnCodeSubscribeNoPermission = "600"
	Kd100ReturnCodeSubscribeKeyExpired   = "601"
	Kd100ReturnCodeSubscribeNotSupport   = "700"
	Kd100ReturnCodeSubscribeDataError    = "701"
	Kd100ReturnCodeSubscribeNoCompany    = "702"
)

// 物流状态值	物流状态名称	高级物流状态值	高级物流状态名称	含义
// 1	揽收	1	揽收	快件揽件
//
//	101	已下单	已经下快件单
//	102	待揽收	待快递公司揽收
//	103	已揽收	快递公司已经揽收
//
// 0	在途	0	在途	快件在途中
//
//	1001	到达派件城市	快件到达收件人城市
//	1002	干线	快件处于运输过程中
//	1003	转递	快件发往到新的收件地址
//
// 5	派件	5	派件	快件正在派件
//
//	501	投柜或驿站	快件已经投递到快递柜或者快递驿站
//
// 3	签收	3	签收	快件已签收
//
//	301	本人签收	收件人正常签收
//	302	派件异常后签收	快件显示派件异常，但后续正常签收
//	303	代签	快件已被代签
//	304	投柜或站签收	快件已从快递柜或者驿站取出签收
//
// 6	退回	6	退回	快件正处于返回发货人的途中
// 4	退签	4	退签	此快件单已退签
//
//	401	已销单	此快件单已撤销
//	14	拒签	收件人拒签快件
//
// 7	转投	7	转投	快件转给其他快递公司邮寄
// 2	疑难	2	疑难	快件存在疑难
//
//	201	超时未签收	快件长时间派件后未签收
//	202	超时未更新	快件长时间没有派件或签收
//	203	拒收	收件人发起拒收快递,待发货方确认
//	204	派件异常	快件派件时遇到异常情况
//	205	柜或驿站超时未取	快件在快递柜或者驿站长时间未取
//	206	无法联系	无法联系到收件人
//	207	超区	超出快递公司的服务区范围
//	208	滞留	快件滞留在网点，没有派送
//	209	破损	快件破损
//	210	销单	寄件人申请撤销寄件
//
// 8	清关	8	清关	快件清关
//
//	10	待清关	快件等待清关
//	11	清关中	快件正在清关流程中
//	12	已清关	快件已完成清关流程
//	13	清关异常	货物在清关过程中出现异常
//
// 14	拒签	\	\	收件人拒签快件
const (
	//Kd100StatusPickUp         = 1 // 1	揽收	1	揽收	快件揽件
	Kd100StatusPickUpAdvanced = 101
	Kd100StatusPickUpPending  = 102
	Kd100StatusPickUpReceived = 103

	//Kd100StatusInTransit         = 0 // 0	在途	0	在途	快件在途中
	Kd100StatusInTransitArrived  = 1001
	Kd100StatusInTransitMain     = 1002
	Kd100StatusInTransitTransfer = 1003

	//Kd100StatusDelivery        = 5 // 5	派件	5	派件	快件正在派件
	Kd100StatusDeliveryCabinet = 501

	//Kd100StatusSigned         = 3 // 3	签收	3	签收	快件已签收
	Kd100StatusSignedSelf     = 301
	Kd100StatusSignedAbnormal = 302
	Kd100StatusSignedAgent    = 303
	Kd100StatusSignedCabinet  = 304

	//Kd100StatusReturned = 6 //6	退回	6	退回	快件正处于返回发货人的途中

	//Kd100StatusReturnedAbnormal       = 4 //4	退签	4	退签	此快件单已退签
	Kd100StatusReturnedAbnormalCancel = 401
	Kd100StatusReturnedRefuse         = 14

	//Kd100StatusReturnedTransfer = 7 //7	转投	7	转投	快件转给其他快递公司邮寄

	//Kd100StatusDifficult                 = 2 //2	疑难	2	疑难	快件存在疑难
	Kd100StatusDifficultTimeoutNotSigned = 201
	Kd100StatusDifficultTimeoutNotUpdate = 202
	Kd100StatusDifficultRefuse           = 203
	Kd100StatusDifficultAbnormal         = 204
	Kd100StatusDifficultCabinetTimeout   = 205
	Kd100StatusDifficultContact          = 206
	Kd100StatusDifficultArea             = 207
	Kd100StatusDifficultStay             = 208
	Kd100StatusDifficultDamage           = 209
	Kd100StatusDifficultCancel           = 210

	//Kd100StatusCustoms          = 8 // 8	清关	8	清关	快件清关
	Kd100StatusCustomsPending   = 10
	Kd100StatusCustomsInTransit = 11
	Kd100StatusCustomsSigned    = 12
	Kd100StatusCustomsAbnormal  = 13

	//Kd100StatusRefuse = 14 //14	拒签	\	\	收件人拒签快件
)

// state	Integer	快递单当前状态，默认为0在途，1揽收，2疑难，3签收，4退签，5派件，8清关，14拒签等10个基础物流状态，如需要返回高级物流状态，请参考 resultv2 传值
const (
	Kd100StatePickUp           = 1  // 1	揽收	1	揽收	快件揽件
	Kd100StateInTransit        = 0  // 0	在途	0	在途	快件在途中
	Kd100StateDelivery         = 5  // 5	派件	5	派件	快件正在派件
	Kd100StateSigned           = 3  // 3	签收	3	签收	快件已签收
	Kd100StateReturned         = 6  // 6	退回	6	退回	快件正处于返回发货人的途中
	Kd100StateReturnedAbnormal = 4  // 4	退签	4	退签	此快件单已退签
	Kd100StateReturnedTransfer = 7  // 7	转投	7	转投	快件转给其他快递公司邮寄
	Kd100StateDifficult        = 2  // 2	疑难	2	疑难	快件存在疑难
	Kd100StateCustoms          = 8  // 8	清关	8	清关	快件清关
	Kd100StateRefuse           = 14 // 14	拒签	\	\	收件人拒签快件
)

// ischeck	Integer	是否签收标记，0未签收，1已签收，请忽略，明细状态请参考state字段
const (
	Kd100IsCheckNotSigned = "0"
	Kd100IsCheckSigned    = "1"
)

// status	String
// polling	监控状态:polling:监控中，shutdown:结束，abort:中止，updateall：重新推送。
// 其中当快递单为已签收时status=shutdown，当message为“3天查询无记录”或“60天无变化时”status= abort ，对于status=abort的状态，需要增加额外的处理逻辑
const (
	Kd100StatusPolling   = "polling"
	Kd100StatusShutdown  = "shutdown"
	Kd100StatusAbort     = "abort"
	Kd100StatusUpdateAll = "updateall"
)

// billstatus	String	got	包括got、sending、check三个状态，由于意义不大，已弃用，请忽略
const (
	Kd100BillStatusGot     = "got"
	Kd100BillStatusSending = "sending"
	Kd100BillStatusCheck   = "check"
)
