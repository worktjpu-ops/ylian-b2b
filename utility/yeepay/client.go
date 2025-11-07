package yeepay

import (
	"bytes"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/net/gtrace"
	"yinglianai.com/utility/yeepay/auth"
	"yinglianai.com/utility/yeepay/auth/signers"
	"yinglianai.com/utility/yeepay/auth/validators"
	"yinglianai.com/utility/yeepay/auth/verifiers"
	"yinglianai.com/utility/yeepay/trace"
)

// Client 易宝支付
type Client struct {
	Client         *gclient.Client
	AppKey         string
	privateKey     *rsa.PrivateKey
	expiredSeconds string
	validator      auth.Validator
	signer         auth.Signer
	testUrl        string
}

// NewClient 初始化易宝客户端
// appKey：appKey，商户平台获取
// privateKey：商户API证书下载后，私钥 apiclient_key.pem 读取后的字符串内容
func NewClient(appKey string, privateKey *rsa.PrivateKey) (c *Client, err error) {
	if appKey == "" || privateKey == nil {
		return nil, errors.New("missing required parameter")
	}
	c = &Client{
		AppKey:         appKey,
		privateKey:     privateKey,
		expiredSeconds: "1800",
		signer:         signers.NewYopRSASigner(privateKey),
	}

	c.Client = gclient.New().SetAgent("user-agent").SetTimeout(time.Minute).
		Use(c.handleSignatureBeforeRequest).
		Use(func(gc *gclient.Client, r *http.Request) (next *gclient.Response, nextErr error) {
			reqBodyContentBytes, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(reqBodyContentBytes))
			defer func() {
				var reqBodyContent string
				var rBodyErr error

				reqBodyContent, rBodyErr = gtrace.SafeContentForHttp(reqBodyContentBytes, r.Header)
				if rBodyErr != nil {
					g.Log().Warningf(r.Context(), "yeepay AddRecord respBodyContent err:%v", err)
				}
				trace.AddRecord(r.Context(), reqBodyContent, next.Response)
			}()

			return gc.Next(r)
		})
	c.validator = validators.NewYopPayResponseValidator(verifiers.NewYopRSAVerifier(privateKey))
	return c, nil
}

// NewClientFromString 初始化易宝客户端
func NewClientFromString(appKey, privateKey string) (client *Client, err error) {
	pri, err := ParseYopPrivateKey(privateKey)
	if err != nil {
		return nil, err
	}
	return NewClient(appKey, pri)
}

// PrivateKey 获取 key
func (c *Client) PrivateKey() *rsa.PrivateKey {
	return c.privateKey
}

// ParseYopPrivateKey 解析 易宝 base 64 key
func ParseYopPrivateKey(privateKeyStr string) (privateKey *rsa.PrivateKey, err error) {
	decodeString, err := base64.StdEncoding.DecodeString(privateKeyStr)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKCS8PrivateKey(decodeString)
	if err != nil {
		return nil, fmt.Errorf("parse private key err:%s", err.Error())
	}
	privateKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not a RSA private key")
	}
	return privateKey, nil
}
