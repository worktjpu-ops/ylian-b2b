package notify

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"

	"yinglianai.com/utility/yeepay/auth"
	"yinglianai.com/utility/yeepay/auth/validators"
	"yinglianai.com/utility/yeepay/consts"
	"yinglianai.com/utility/yeepay/trace"
)

// Handler 通知处理器，使用前先设置验签和解密的算法套件
type Handler struct {
	cipherSuites map[string]CipherSuite
}

// CipherSuite 算法套件，包括验签和解密
type CipherSuite struct {
	signatureType string
	validator     validators.YopPayNotifyValidator
	unpacker      Unpacker
}

// NewEmptyHandler 创建一个不包含算法套件的空通知处理器
func NewEmptyHandler() *Handler {
	return &Handler{
		cipherSuites: map[string]CipherSuite{},
	}
}

// AddCipherSuite 添加一个算法套件
func (h *Handler) AddCipherSuite(cipherSuite CipherSuite) *Handler {
	h.cipherSuites[cipherSuite.signatureType] = cipherSuite
	return h
}

// AddRSAWithAES 添加一个 RSA + AES 的算法套件
func (h *Handler) AddRSAWithAES(verifier auth.Verifier, unpacker Unpacker) *Handler {
	v := CipherSuite{
		signatureType: consts.RsaSignatureType,
		validator:     *validators.NewYopPayNotifyValidator(verifier),
		unpacker:      unpacker,
	}
	return h.AddCipherSuite(v)
}

// ParseNotifyRequest 从 HTTP 请求(http.Request) 中解析 易宝支付通知(notify.Request)
func (h *Handler) ParseNotifyRequest(ctx context.Context, req *http.Request, data any) ([]byte, error) {
	signType := consts.RsaSignatureType
	suite, ok := h.cipherSuites[signType]
	if !ok {
		return nil, fmt.Errorf("unsupported yeepay-Signature-Type: %s", signType)
	}
	content, signature, err := suite.unpacker.Unpack(ctx, req)
	if err != nil {
		return nil, err
	}
	if err = suite.validator.Validate(ctx, signType, string(content), string(signature)); err != nil {
		return nil, fmt.Errorf("invalid notification, err: %v", err)
	}
	if err = json.Unmarshal(content, &data); err != nil {
		return nil, fmt.Errorf("unmarshal plaintext to content failed: %v", err)
	}
	trace.AddNotifyRecord(ctx, req, content)
	return content, nil
}

// NewRSANotifyHandler 创建一个 RSA 的通知处理器，它包含 AES 解密能力
func NewRSANotifyHandler(pri *rsa.PrivateKey, verifier auth.Verifier) (*Handler, error) {
	return NewEmptyHandler().AddRSAWithAES(verifier, NewYopUnpack(pri)), nil
}
