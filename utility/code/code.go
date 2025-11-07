package code

import (
	"github.com/gogf/gf/v2/errors/gcode"
)

var (
	LoginFail               = gcode.New(1000, "登录失败,请联系管理员", nil)
	LoginPwdFailed          = gcode.New(1001, "用户不存在或者密码不正确", nil)
	LoginSmsFailed          = gcode.New(1002, "用户不存在或者验证码不正确", nil)
	LoginDisableStoreFailed = gcode.New(1005, "登录的店铺已被禁用，登录失败", nil)

	LoginFailedLock = gcode.New(1010, "账号已被锁定", nil)
	LoginStateLock  = gcode.New(1020, "您的账号已被禁用,请联系管理员", nil)
)
var (
	AuthNeedLogin    = gcode.New(1100, "需要登录", nil)      // http.StatusUnauthorized
	AuthNoPermission = gcode.New(1110, "无权限", nil)       // http.StatusForbidden
	AuthNoDataWPerm  = gcode.New(1120, "无操作权限", nil)     // 数据操作权限
	AuthNoDataRPerm  = gcode.New(1130, "无访问权限", nil)     // 数据访问权限
	AuthTokenExpire  = gcode.New(1140, "Token 已过期", nil) // http.StatusForbidden
)

var (
	SmsPhoneValidFail = gcode.New(1210, "手机号码不准确", nil)
	SmsSendFail       = gcode.New(1220, "发送短信失败，请稍后再试吧", nil)
	SmsExpire         = gcode.New(1230, "验证码已过期，请重新获取", nil)
	SmsValidFail      = gcode.New(1240, "验证码不正确，请重新输入", nil)
	SmsHasSend        = gcode.New(1250, "短信验证码已发送，请稍后再试", nil)
)
var (
	OcrErr = gcode.New(1310, "OCR识别失败", nil)
)
var (
	RegisterFail             = gcode.New(1300, "注册失败", nil)
	RegisterPhoneHasUsed     = gcode.New(1310, "手机号已经绑定过，不可以使用此手机号注册", nil)
	RegisterNewPhoneHasUsed  = gcode.New(1311, "新手机号已被绑定", nil)
	RegisterAccountHasExists = gcode.New(1320, "用户已经存在,请更换用户名", nil)
)
var (
	ShareCodeBindFail = gcode.New(1400, "分享码绑定失败", nil)
	ShareCodeExpire   = gcode.New(1410, "分享码已过期", nil)
)

var (
	UserNoExists = gcode.New(2110, "用户信息不存在", nil)

	StoreNoExists   = gcode.New(2210, "店铺信息不存在", nil)
	StoreNameRepeat = gcode.New(2211, "店铺名称重复", nil)
	StoreNoAudit    = gcode.New(2220, "当前店铺暂未认证，请先认证", nil)
	StoreAuditFail  = gcode.New(2221, "审核失败", nil)
	StoreEntryFail  = gcode.New(2222, "审核失败", nil)
)
var (
	OrderCreateFail   = gcode.New(3000, "订单创建失败", nil)
	OrderShippingFail = gcode.New(3010, "订单发货失败", nil)
	OrderReceiveFail  = gcode.New(3020, "订单收货失败", nil)
	OrderCancelFail   = gcode.New(3030, "订单取消失败", nil)
	OrderCommentFail  = gcode.New(3040, "订单评论失败", nil)
	OrderPickingFail  = gcode.New(3050, "订单出库失败", nil)
	OrderPayFail      = gcode.New(3060, "订单支付失败", nil)

	OrderNoExists         = gcode.New(3100, "订单信息不存在", nil)
	OrderAlreadyCancel    = gcode.New(3200, "订单已取消", nil)
	OrderReturnClose      = gcode.New(3300, "订单售后已关闭", nil)
	OrderReturnApplying   = gcode.New(3310, "订单售后已关闭", nil)
	OrderReturnStateFail  = gcode.New(3320, "审核失败", nil)
	OrderReturnRefundFail = gcode.New(3321, "退款失败", nil)
)
var (
	CartAddFail = gcode.New(3200, "添加采购清单失败", nil)
)
var (
	ProductCreateFail       = gcode.New(4000, "商品创建失败", nil)
	ProductCategoryNoExists = gcode.New(4011, "分类不存在", nil)
	ProductGroupNoExists    = gcode.New(4012, "分组不存在", nil)
	ProductSpecNoExists     = gcode.New(4013, "规格不存在", nil)
	ProductAssistNoExists   = gcode.New(4014, "属性不存在", nil)
	ProductTagNoExists      = gcode.New(4015, "标签不存在", nil)
	ProductTagExists        = gcode.New(4016, "标签已存在", nil)

	ProductGroupCreateFail = gcode.New(4100, "商品分组创建失败", nil)

	ProductNoExists       = gcode.New(4200, "商品不存在", nil)
	ProductSpecAddFail    = gcode.New(4210, "规格添加失败", nil)
	ProductSpecEditFail   = gcode.New(4211, "规格编辑失败", nil)
	ProductSpecRemoveFail = gcode.New(4212, "规格删除失败", nil)

	ProductUnitNoExists = gcode.New(4220, "单位不存在", nil)
)

var (
	PayPwdCreateFail = gcode.New(5000, "支付密码设置失败", nil)
)
var (
	CustomerNoExists       = gcode.New(6100, "客户不存在", nil)
	CustomerRepeatAdd      = gcode.New(6110, "客户已存在，不能重复添加", nil)
	CustomerAddFail        = gcode.New(6111, "客户添加失败", nil)
	CustomerApplyNoExists  = gcode.New(6120, "客户申请不存在", nil)
	CustomerApplyFail      = gcode.New(6121, "申请失败", nil)
	CustomerApplyRepeat    = gcode.New(6122, "重复申请", nil)
	CustomerApplyAuditFail = gcode.New(6123, "审核失败", nil)

	TagNoExists   = gcode.New(6200, "标签不存在", nil)
	TagNameRepeat = gcode.New(6210, "标签名称已存在", nil)
)

var (
	SupplierNameRepeat  = gcode.New(7000, "供应商名称重复", nil)
	SupplierCodeRepeat  = gcode.New(7001, "供应商编码重复", nil)
	WarehouseNameRepeat = gcode.New(7010, "仓库名称重复", nil)
	WarehouseNumRepeat  = gcode.New(7011, "仓库编码重复", nil)
)
