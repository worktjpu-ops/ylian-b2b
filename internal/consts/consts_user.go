package consts

import "yinglianai.com/internal/model"

// store_type 店铺类型(ENUM): 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
const (
	StoreTypeBuyer      model.StoreTypeEnum = 1
	StoreTypeBuyerGroup model.StoreTypeEnum = 11

	StoreTypeSeller model.StoreTypeEnum = 2
	StoreTypeYL     model.StoreTypeEnum = 3
)

// user_type 用户类型(ENUM): b-卖家店铺; s-供应商店铺；
const (
	UserTypeBuyer  model.UserTypeEnum = "b"
	UserTypeSeller model.UserTypeEnum = "s"
	UserTypeAdmin  model.UserTypeEnum = "a"
)

// UserState            uint        `json:"user_state" ` 状态(ENUM):0-锁定;1-已激活;2-未激活;3-已废弃;
const (
	UserStateLocking     uint = 0 //用户状态:锁定
	UserStateActivation  uint = 1 //用户状态:已激活
	UserStateUnactivated uint = 2 //用户状态:未激活
	UserStateAbandoned   uint = 3 //用户状态:已废弃
)

// UserGender           uint        `json:"user_gender"            ` // 性别(ENUM):0-保密;1-男;  2-女;
const (
	UserGenderUnknown = iota // 保密
	UserGenderMale           // 男
	UserGenderFemale         // 女
)

// SmsKey      string `p:"sms_key"` 短信应用场景：login 登录；register 注册；reset_password 重置密码；bind_mobile 绑定手机号；unbind_mobile 解绑手机号；modify_mobile 修改手机号；modify_email 修改邮箱；modify_password 修改密码；verify_email 验证邮箱；verify_mobile 验证手机号；verify_email_code 验证邮箱验证码；verify_mobile_code 验证手机验证码；verify_email_code 验证
const (
	SmsKeyLogin          = "login"          //短信应用场景：登录
	SmsKeyRegister       = "register"       //短信应用场景：注册
	SmsKeyResetPassword  = "reset_pwd"      //短信应用场景：重置密码
	SmsKeyModifyPassword = "modify_pwd"     //短信应用场景：修改密码
	SmsKeyModifyMobile   = "modify_mobile"  //短信应用场景：修改手机号
	SmsKeyPwdPassword    = "modify_pay_pwd" //短信应用场景：修改支付密码
)

const (
	HttpYStoreId   = "Y-Store-Id"
	HttpYShareCode = "Y-Share-Code"
)

// StoreStateId  店铺资料审核状态(ENUM): 3210-未审核;   3220-审核中 ;3230-审核不通过 ;  3240-审核通过
const (
	StoreStateNoAudit     model.StoreStateEnum = 3210 //未审核
	StoreStateWaitAudit   model.StoreStateEnum = 3220 //审核中
	StoreStateAuditFailed model.StoreStateEnum = 3230 //审核不通过
	StoreStateAuditPassed model.StoreStateEnum = 3240 //审核通过
)

// StoreCertId   店铺资料认证状态(ENUM): 3210-未认证;   [3220-初次认证中;  3225 -重新认证中] 认证中;  3230-已认证
const (
	StoreCertNoCert     model.StoreCertEnum = 3210 //未认证
	StoreCertWaitCert   model.StoreCertEnum = 3220 //初次认证中
	StoreCertWaitReCert model.StoreCertEnum = 3225 //重新认证中
	StoreCertCertPassed model.StoreCertEnum = 3230 //已认证
)
