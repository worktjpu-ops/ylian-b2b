package consts

// "act_receive_type" IS '领取类型：GetIt 直接领取；Pay 付费领取；Condition 满足条件领取';
const (
	ActivityReceiveTypeGetIt     = "GetIt"     //直接领取
	ActivityReceiveTypePay       = "Pay"       //付费领取
	ActivityReceiveTypeCondition = "Condition" //满足条件领取
)

// "act_validity_type" IS '卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；';
const (
	ActivityValidityTypeForever      = "Forever"      //永久有效
	ActivityValidityTypeWithInDate   = "WithInDate"   //限期天内有效
	ActivityValidityTypeWithInPeriod = "WithInPeriod" //限期时间段内有效
)

// "act_state" IS '活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭';
const (
	ActivityStateNormal    = 1 //正常
	ActivityStateEnd       = 2 //已结束
	ActivityStateClose     = 3 //管理员关闭
	ActivityStateShopClose = 4 //商家关闭
)

// "act_type_id" IS '权益类型: 1001 会员价；1002 打折；1003 包邮';
const (
	ActivityTypeIdMemberPrice  = 1001 //会员价
	ActivityTypeIdDiscount     = 1002 //打折
	ActivityTypeIdFreeShipping = 1003 //包邮
)

// "act_receive_limit" IS '领取限制，用于检索：-1 不限次数; >0 限制次数';
const (
	ActivityReceiveLimitUnlimited = -1 //不限次数
)

// "act_type_key" IS '权益子类型：SetPrice 指定价格；Discount 打折；Reduce 减价';
const (
	ActivityTypeKeySetPrice = "SetPrice" //指定价格
	ActivityTypeKeyDiscount = "Discount" //打折
	ActivityTypeKeyReduce   = "Reduce"   //减价
)

// Tag IS '标签：Using-使用中；Disabled-已禁用；Expired-已过期';
const (
	ActivityListTagUsing    = "Using"    //使用中
	ActivityListTagDisabled = "Disabled" //已禁用
	ActivityListTagExpired  = "Expired"  //已过期
)

// "apply_state" IS '申请状态(ENUM):1-申请中;2-已同意;3-已驳回;';
const (
	ActivityApplyStateApplying = 1 //申请中
	ActivityApplyStateAgree    = 2 //已同意
	ActivityApplyStateReject   = 3 //已驳回
)
const (
	ACTIVITY_TYPE_BARGAIN          uint = 1101 //加价购
	ACTIVITY_TYPE_GIFT             uint = 1102 //店铺满赠-小礼品
	ACTIVITY_TYPE_LIMITED_DISCOUNT uint = 1103 //限时折扣
	ACTIVITY_TYPE_PACKAGE_DISCOUNT uint = 1104 //优惠套装
	ACTIVITY_TYPE_VOUCHER          uint = 1105 //店铺优惠券  coupon 优惠券
	ACTIVITY_TYPE_LOTTERY          uint = 1106 //砸金蛋/幸运大抽奖
	ACTIVITY_TYPE_REDUCTION        uint = 1107 //满减
	ACTIVITY_TYPE_FULL_RETURN      uint = 1108 //满返
	ACTIVITY_TYPE_POINT_SHOPPING   uint = 1109 //积分换购

	ACTIVITY_TYPE_FLASHSALE         uint = 1122 //秒杀
	ACTIVITY_TYPE_GROUPBOOKING      uint = 1123 //拼团
	ACTIVITY_TYPE_CUTPRICE          uint = 1124 //砍价
	ACTIVITY_TYPE_YIYUAN            uint = 1125 //一元购
	ACTIVITY_TYPE_GROUPBUY_STORE    uint = 1126 //团购
	ACTIVITY_TYPE_PF_GROUPBUY_STORE uint = 1127 //批发团购

	ACTIVITY_TYPE_MARKETING          uint = 1131 //市场活动
	ACTIVITY_TYPE_GIFTBAG            uint = 1132 //礼包活动
	ACTIVITY_TYPE_MULTIPLEDISCOUNT   uint = 1133 //多件折
	ACTIVITY_TYPE_BATDISCOUNT        uint = 1135 //阶梯价
	ACTIVITY_TYPE_MULTIPLE_POINTS    uint = 1136 //多倍积分
	ACTIVITY_TYPE_POP                uint = 1137 //弹窗活动
	ACTIVITY_TYPE_REDUCTION_AGAIN    uint = 1140 //折上折
	ACTIVITY_TYPE_REDEMPTION_VOUCHER uint = 1141 //提货券

	ACTIVITY_TYPE_TODAYHOT     uint = 5001 //今日爆款
	ACTIVITY_TYPE_DAILYGOOD    uint = 5002 //每日好店
	ACTIVITY_TYPE_SECONDSKILL  uint = 5003 //限时秒杀
	ACTIVITY_TYPE_SECONDSEVERY uint = 5004 //天天秒淘
	ACTIVITY_TYPE_ZEROBUY      uint = 5005 //零元购
	ACTIVITY_TYPE_HIGHRETURN   uint = 5006 //高额返区

	ACTIVITY_GROUPBOOKING_SALE_PRICE     uint = 1 //以固定折扣购买
	ACTIVITY_GROUPBOOKING_FIXED_AMOUNT   uint = 2 //以固定价格购买
	ACTIVITY_GROUPBOOKING_FIXED_DISCOUNT uint = 3 //优惠固定金额

	VOUCHER_STATE_UNUSED   uint = 1501 //未用
	VOUCHER_STATE_USED     uint = 1502 //已用
	VOUCHER_STATE_TIMEOUT  uint = 1503 //过期
	VOUCHER_STATE_DEL      uint = 1504 //收回
	VOUCHER_STATE_UNTIMELY uint = 1505 //未到使用时间

	MARKRTING_ACTIVITY_JOIN_BY_DEFAULT uint = 1 //参加活动
	MARKRTING_ACTIVITY_JOIN_BY_QRCODE  uint = 2 //通过二维码参加

	ACTIVITY_GROUPBOOKING_FAIL        uint = 0 //拼团状态:0-失败
	ACTIVITY_GROUPBOOKING_SUCCESS     uint = 1 //拼团状态:1-成功
	ACTIVITY_GROUPBOOKING_UNDERWAY    uint = 2 //拼团状态:2-进行中
	ACTIVITY_GROUPBOOKING_INEFFECTIVE uint = 3 //拼团状态:3-未生效, 待团长付款
)
