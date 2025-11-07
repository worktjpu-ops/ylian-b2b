package oss

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/model"
)

type aliyunOSS struct {
	accessKeyId     string
	accessKeySecret string
	endpoint        string
	defaultBucket   string
}

type configPolicy struct {
	Expiration string  `json:"expiration"` // 指定policy的过期时间，以ISO8601 GMT时间表示。例如指定为2023-12-03T13:00:00.000Z
	Conditions [][]any `json:"conditions"` // 用于指定POST请求表单域的合法值。
}

// GetPostSignature 预签名
func (o *aliyunOSS) GetPostSignature(in *model.OSSPostSignatureInput) (*model.OSSPostSignatureOutput, error) {
	if in.ExpireInSec < 0 {
		return nil, gerror.New("expireInSec must be positive")
	}
	tokenExpire := time.Now().Add(time.Second * time.Duration(in.ExpireInSec)).UTC().Format(time.RFC3339)

	conditions := make([][]any, 0)
	if len(in.FileType) == 0 {
		in.FileType = []string{"no/type"}
	}
	conditions = append(conditions, []any{"in", "$content-type", in.FileType})
	if in.FileSize > 0 {
		conditions = append(conditions, []any{"content-length-range", 0, in.FileSize})
	}
	if strings.HasSuffix(in.Filename, "/") {
		conditions = append(conditions, []any{"starts-with", "$key", in.Filename})
	} else {
		conditions = append(conditions, []any{"eq", "$key", in.Filename})
	}

	policy := &configPolicy{
		Expiration: tokenExpire,
		Conditions: conditions,
	}
	result, err := json.Marshal(policy)
	if err != nil {
		return nil, gerror.Newf("callback json err: %s", err)
	}

	encodedResult := base64.StdEncoding.EncodeToString(result)
	return &model.OSSPostSignatureOutput{
		AccessKeyId: o.accessKeyId,
		Signature:   o.signature(encodedResult),
		Policy:      encodedResult,
		Host:        o.getHost(o.defaultBucket),
		Filename:    in.Filename,
	}, nil
}

func (o *aliyunOSS) getHost(bucket string) string {
	if bucket == "" {
		bucket = o.defaultBucket
	}
	return strings.Replace(o.endpoint, "://", "://"+bucket+".", 1)
}

func (o *aliyunOSS) signature(data string) string {
	h := hmac.New(sha1.New, []byte(o.accessKeySecret))
	_, _ = io.WriteString(h, data)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// newAliyunOSS 获取实例
func newAliyunOSS(endpoint, accessKeyId, accessKeySecret string) *aliyunOSS {
	return &aliyunOSS{
		accessKeyId:     accessKeyId,
		accessKeySecret: accessKeySecret,
		endpoint:        endpoint,
	}
}
