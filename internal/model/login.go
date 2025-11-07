package model

type LoginInput struct {
	UserAccount string `json:"user_account"  v:"required#请输入用户账号"           `  // 用户账号
	Password    string `json:"password"      v:"required#请输入用户密码"           `  // 用户密码
	VerifyCode  string `json:"verify_code"   dc:"验证码"                        ` // 验证码
	VerifyKey   string `json:"verify_key"    dc:"验证码KEY"                    `  // 验证码KEY
	Encrypt     bool   `json:"encrypt"       dc:"密码是否加密"                    `  // 密码是否加密

	UserId   uint         `json:"user_id"`
	UserType UserTypeEnum `json:"user_type"`
}
type LoginSmsInput struct {
	UserAccount string `json:"user_account"` // 用户账号
	CountryCode string `json:"country_code"` // 区号
	Sms         string `json:"sms"         ` // 用户密码

	UserType UserTypeEnum `json:"user_type"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 注册
// ---------------------------------------------------------------------------------------------------------------------

type RegisterInput struct {
	Phone       string       `json:"phone"    `
	Sms         string       `json:"sms"      `
	CountryCode string       `json:"country_code"`
	Password    string       `json:"password" `
	UserType    UserTypeEnum `json:"user_type"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 店铺注册
// ---------------------------------------------------------------------------------------------------------------------

type StoreRegisterInput struct {
	RegisterInput
	StoreCreateInput
}

// ---------------------------------------------------------------------------------------------------------------------
// TOKEN
// ---------------------------------------------------------------------------------------------------------------------

type Token struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
}

type LoginOutput struct {
	UserId uint `json:"user_id"`
	Token
}

type LoginByWechatInput struct {
	Code     string       `json:"code"`
	UserType UserTypeEnum `json:"user_type"`
}
