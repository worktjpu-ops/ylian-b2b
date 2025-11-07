package utility

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-jwt/jwt/v5"
	"yinglianai.com/internal/model"
)

// 指定加密密钥
var jwtSecret = []byte("6rizyzqnf988hrmdvh4qjxmxxto0orzu")

const (
	AccessTokenType  = "access_token"
	RefreshTokenType = "refresh_token"
)

const issuer = "YingLian"

// BizUserClaims 是一些实体（通常指的用户）的状态和额外的元数据
type BizUserClaims struct {
	UserId       uint                `json:"user_id"`
	UserAccount  string              `json:"user_account"`
	UserSalt     string              `json:"user_salt"`
	UserType     string              `json:"user_type"`
	UserNickname string              // User Nickname.
	RoleId       []int64             `json:"role_id"` // 角色编号  0-用户;2-商家;3-门店;9-平台;
	StoreId      uint                // 店铺编号
	StoreGroupId int64               // 集团组织编号
	StoreName    string              // 店铺名称
	ClientId     uint                // 后台管理-admin=1;移动端front=0
	StoreType    model.StoreTypeEnum // 店铺类型
	tokenType    string
	OpenId       string `json:"open_id"`
	SessionKey   string `json:"session_key"`
	jwt.RegisteredClaims
}

var _ jwt.ClaimsValidator = (*BizUserClaims)(nil)

func (c *BizUserClaims) Validate() error {
	if c.Issuer != issuer {
		return gerror.New("非法 token")
	}
	if c.ExpiresAt == nil || time.Now().After(c.ExpiresAt.Time) {
		return gerror.New("token 已失效")
	}
	if c.Subject != c.tokenType {
		return gerror.New("非法 token 类型")
	}

	return nil
}

func getTokenSecret(ctx context.Context) []byte {
	tokenSecret, _ := g.Cfg("jwt").Get(ctx, "jwt.tokenSecret", jwtSecret)
	return tokenSecret.Bytes()
}

func generateBizUserClaims(user *model.ContextUser, subject string, expireTime time.Time) *BizUserClaims {
	return &BizUserClaims{
		UserId:       user.UserId,
		UserAccount:  user.UserAccount,
		UserSalt:     user.UserSalt,
		UserNickname: user.UserNickname,
		UserType:     user.UserType,
		RoleId:       user.RoleId,
		StoreId:      user.StoreId,
		StoreGroupId: user.StoreGroupId,
		StoreType:    user.StoreType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   subject,
			Audience:  []string{},
			ExpiresAt: jwt.NewNumericDate(expireTime),
		},
		OpenId:     user.OpenId,
		SessionKey: user.SessionKey,
	}
}

// generateToken 生成token
func generateToken(ctx context.Context, claims *BizUserClaims) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(getTokenSecret(ctx))
}

// GetAccessTokenTtl 获取访问 token 过期时间
func GetAccessTokenTtl(ctx context.Context) int64 {
	tokenTtl, _ := g.Cfg("jwt").Get(ctx, "jwt.tokenTtl", 3600)
	return tokenTtl.Int64()
}

// GenerateAccessToken 生成访问 token
func GenerateAccessToken(ctx context.Context, user *model.ContextUser) (string, error) {
	expireTime := time.Now().Add(time.Second * time.Duration(GetAccessTokenTtl(ctx)))

	return generateToken(ctx, generateBizUserClaims(user, AccessTokenType, expireTime))
}

// GenerateRefreshToken 生成刷新 token
func GenerateRefreshToken(ctx context.Context, user *model.ContextUser) (string, error) {
	refreshTtl, _ := g.Cfg("jwt").Get(ctx, "jwt.tokenRefreshTtl", 20160)
	expireTime := time.Now().Add(time.Second * time.Duration(refreshTtl.Int64()))

	return generateToken(ctx, generateBizUserClaims(user, RefreshTokenType, expireTime))
}

// parseToken 根据传入的token值获取到Claims对象信息，（进而获取其中的用户名和密码）
func parseToken(ctx context.Context, token string, claims jwt.Claims) error {
	tokenClaims, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return getTokenSecret(ctx), nil
	})

	if err == nil && tokenClaims.Valid {
		return nil
	}

	return err
}

// ParseAccessToken 解析 jwt
func ParseAccessToken(ctx context.Context, token string) (*BizUserClaims, error) {
	claims := &BizUserClaims{tokenType: AccessTokenType}
	err := parseToken(ctx, token, claims)
	if err != nil {
		return nil, err
	}
	return claims, nil
}

func ParseRefreshToken(ctx context.Context, token string) (*BizUserClaims, error) {
	claims := &BizUserClaims{tokenType: RefreshTokenType}
	err := parseToken(ctx, token, claims)
	if err != nil {
		return nil, err
	}
	return claims, nil
}
