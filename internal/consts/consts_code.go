package consts

const (
	DEMAND_STATE_CONDUCT uint = 1000 //采购中
	DEMAND_STATE_REJECT  uint = 1030 //被驳回
	DEMAND_STATE_EXAMINE uint = 1040 //审核中

	VIRTUAL_ORDER_USED    uint = 2101 //虚拟订单已使用
	VIRTUAL_ORDER_UNUSE   uint = 2100 //虚拟订单未使用
	VIRTUAL_ORDER_TIMEOUT uint = 2103 //虚拟订单过期

	SOURCE_TYPE_OTHER uint = 2310 //来源于其它
	SOURCE_TYPE_PC    uint = 2311 //来源于pc端
	SOURCE_TYPE_H5    uint = 2312 //来源于H5端
	SOURCE_TYPE_APP   uint = 2313 //来源于APP
	SOURCE_TYPE_MP    uint = 2314 //来源于小程序

	SOURCE_FROM_OTHER   uint = 2320 //来源于其它
	SOURCE_FROM_WECHAT  uint = 2321 //来源于微信平台，包含公众号，小程序等等
	SOURCE_FROM_BAIDU   uint = 2322 //来源于百度
	SOURCE_FROM_ALIPAY  uint = 2323 //来源于支付宝
	SOURCE_FROM_TOUTIAO uint = 2324 //来源于头条

	//状态
	SETTLEMENT_STATE_WAIT_OPERATE       uint = 2401 //已出账
	SETTLEMENT_STATE_SELLER_COMFIRMED   uint = 2402 //商家已确认
	SETTLEMENT_STATE_PLATFORM_COMFIRMED uint = 2403 //平台已审核
	SETTLEMENT_STATE_FINISH             uint = 2404 //结算完成

	ORDER_RETURN_NO  uint = 2500 //无退货
	ORDER_RETURN_ING uint = 2501 //退货中
	ORDER_RETURN_END uint = 2502 //退货完成

	ORDER_REFUND_STATE_NO  uint = 2600 //无退款
	ORDER_REFUND_STATE_ING uint = 2601 //退款中
	ORDER_REFUND_STATE_END uint = 2602 //退款完成

	ORDER_TYPE_DD uint = 3061 //订单类型
	ORDER_TYPE_DC uint = 3063 //线下收银
	ORDER_TYPE_FX uint = 3062 //分销订单
	ORDER_TYPE_TH uint = 3066 //分销订单
	ORDER_TYPE_MD uint = 3068 //转单大厅订单
	ORDER_TYPE_PT uint = 3069 //跑腿订单

	ORDER_TYPE_XQ uint = 4034 //需求订单
	ORDER_TYPE_FW uint = 4035 //服务订单
	ORDER_TYPE_XX uint = 5000 //线下记账

	ACTIVITY_STATE_WAITING  uint = 0 //活动状态:0-未开启
	ACTIVITY_STATE_NORMAL   uint = 1 //活动状态:1-正常
	ACTIVITY_STATE_FINISHED uint = 2 //活动状态:2-已结束
	ACTIVITY_STATE_CLOSED   uint = 3 //活动状态:3-管理员关闭

	GET_VOUCHER_FREE        uint = 1 //活动状态:1-免费参与
	GET_VOUCHER_BY_POINT    uint = 2 //活动状态:2-积分参与
	GET_VOUCHER_BY_PURCHASE uint = 3 //活动状态:3-购买参与
	GET_VOUCHER_BY_SHARE    uint = 4 //活动状态:4-分享参与

	ACTIVITY_GROUP_BOOKING_FAIL     uint = 0 //拼团状态:0-失败
	ACTIVITY_GROUP_BOOKING_SUCCESS  uint = 1 //拼团状态:1-成功
	ACTIVITY_GROUP_BOOKING_UNDERWAY uint = 2 //拼团状态:2-进行中

	CART_GET_TYPE_BUY     uint = 1 //购买
	CART_GET_TYPE_POINT   uint = 2 //积分兑换
	CART_GET_TYPE_GIFT    uint = 3 //赠品
	CART_GET_TYPE_BARGAIN uint = 4 //活动促销

	/*
	   BILL_TYPE_PO   uint  = 4001   //购货单
	   BILL_TYPE_PORO uint  = 4002   //销货退货单
	   BILL_TYPE_OI   uint  = 4003   //其他入库单
	   BILL_TYPE_SO   uint  = 4031   //销货单
	   BILL_TYPE_SORO uint  = 4032   //购货退货单
	   BILL_TYPE_OO   uint  = 4033   //其他出库单
	*/

	//修改掉，和订单状态对应。
	ORDER_PROCESS_SUBMIT uint = 3070 //【客户】提交订单1OrderOrder

	ORDER_PROCESS_PAY            uint = 2010 //待支付Order
	ORDER_PROCESS_CHECK          uint = 2011 //订单审核1OrderOrder
	ORDER_PROCESS_FINANCE_REVIEW uint = 2013 //财务审核0OrderOrder
	ORDER_PROCESS_OUT            uint = 2020 //出库审核商品库存在“出库审核”节点完成后扣减，如需进行库存管理或核算销售成本毛利，需开启此节点。0OrderOrder
	ORDER_PROCESS_SHIPPED        uint = 2030 //发货确认如需跟踪订单物流信息，需开启此节点0OrderOrder
	ORDER_PROCESS_RECEIVED       uint = 2040 //【客户】收货确认0OrderOrder

	ORDER_PROCESS_FINISH uint = 3098 //完成1OrderOrder

	RETURN_PROCESS_SUBMIT               uint = 3100 //【客户】提交退单1ReturnReturn
	RETURN_PROCESS_CHECK                uint = 3105 //退单审核1ReturnReturn
	RETURN_PROCESS_RECEIVED             uint = 3110 //收货确认0ReturnReturn
	RETURN_PROCESS_REFUND               uint = 3115 //退款确认0ReturnReturn
	RETURN_PROCESS_RECEIPT_CONFIRMATION uint = 3120 //客户】收款确认0ReturnReturn
	RETURN_PROCESS_FINISH               uint = 3125 //完成1ReturnReturn3130-商家拒绝退货
	RETURN_PROCESS_REFUSED              uint = 3130 //-商家拒绝退货
	RETURN_PROCESS_CANCEL               uint = 3135 //-买家取消

	PLANTFORM_RETURN_STATE_WAITING  uint = 3180 //申请状态平台(ENUM):3180-处理中
	PLANTFORM_RETURN_STATE_AGREE    uint = 3181 //为待管理员处理卖家同意或者收货后
	PLANTFORM_RETURN_PROCESS_FINISH uint = 3182 //-为已完成

	TRADE_TYPE_HALL_FEE uint = 1221 //需求订单

	TRADE_TYPE_BUY_POINTS  uint = 1223 //购买积分
	TRADE_TYPE_SALE_POINTS uint = 1224 //销售积分
	TRADE_TYPE_STORE_RENEW uint = 1225 //店铺续费

	TRADE_TYPE_BUY_POSTER    uint = 1226 //购买广告
	TRADE_TYPE_SHOPPING_CARD uint = 1227 //充值卡消费
	TRADE_TYPE_DEPOSIT_CARD  uint = 1228 //充值卡充值

	TRADE_TYPE_OFFLINE_INCREASE uint = 1501 //线下记账收入
	TRADE_TYPE_OFFLINE_DECREASE uint = 1502 //线下记账支出

	TRADE_TYPE_DOCTOR_BUY     uint = 1503 //购物
	TRADE_TYPE_DOCTOR_SERVICE uint = 1504 //销售

	TRADE_TYPE_XQ_BUY     uint = 1505 //购物
	TRADE_TYPE_XQ_SERVICE uint = 1506 //销售

	ORDER_ITEM_EVALUATION_NO      uint = 0 //未评价
	ORDER_ITEM_EVALUATION_YES     uint = 1 //已评价
	ORDER_ITEM_EVALUATION_TIMEOUT uint = 2 //失效评价

	ORDER_PICKUP_CODE_UNUSED  uint = 0 //未评价
	ORDER_PICKUP_CODE_USED    uint = 1 //已评价
	ORDER_PICKUP_CODE_TIMEOUT uint = 2 //失效评价

	ORDER_EVALUATION_NO      uint = 0 //未评价
	ORDER_EVALUATION_YES     uint = 1 //已评价
	ORDER_EVALUATION_TIMEOUT uint = 2 //失效评价

	ORDER_NOT_NEED_RETURN_GOODS uint = 0 //不用退货
	ORDER_NEED_RETURN_GOODS     uint = 1 //需要退货

	ORDER_REFUND         uint = 1 //1-退款申请 2-退货申请 3-虚拟退款
	ORDER_RETURN         uint = 2 //需要退货
	ORDER_VIRTUAL_REFUND uint = 3 //需要退货

	USER_CERTIFICATION_NO     uint = 0 //0-未实名认证 1-已实名认证 2-提交资料袋审核
	USER_CERTIFICATION_VERIFY uint = 1 // 待审核
	USER_CERTIFICATION_YES    uint = 2 // 认证通过
	USER_CERTIFICATION_FAILED uint = 3 //认证失败

	TO_STORE_SERVICE     uint = 1001 //到店取货
	DOOR_TO_DOOR_SERVICE uint = 1002 // 上门服务

	ORDER_AUTO_TRANSFER_HALL_TIME float64 = 0.5 //用户付款后多长时间没被接单就转到抢单大厅
	ORDER_AUTO_REFUND_TIME        float64 = 1   //用户付款后多长时间没被接单就自动退款

	SUPPLY_TASK_STATE_BIDDING    uint = 2000 //竞标中
	SUPPLY_TASK_STATE_OVER       uint = 2010 //已结束
	SUPPLY_TASK_STATE_ACCEPTANCE uint = 2020 //验收完成

	LIVEANCHOR_COMMIT uint = 1 // 提交
	LIVEANCHOR_PASS   uint = 2 // 已审核通过
	LIVEANCHOR_REFUSE uint = 3 // 审核拒绝

	CHECK_STATE_NO   uint = 1000 //不需处理
	CHECK_STATE_TODO uint = 1001 //待处理
	CHECK_STATE_OK   uint = 1002 //处理完成
	CHECK_STATE_ERR  uint = 1003 //异常

	CONTRACT_TYPE_7_RETURN    uint = 1001 //7天无理由退货
	CONTRACT_TYPE_DENY_RETURN uint = 1006 //不支持退货

	ADMIN_PLANTFORM_USERID uint = 10001 // 颖链后台超级管理员
	AdminPlatformStoreId   uint = 1000  // 颖链后台超级管理员
)
