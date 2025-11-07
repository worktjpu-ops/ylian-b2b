package yeepay

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/utility/yeepay/consts"
)

const ISO8601 = "2006-01-02T15:04:05Z"

var headers = []string{consts.HeaderAppKey, consts.HeaderContentSha256, consts.HeaderRequestID}

var nowFunc = func() time.Time {
	return time.Now()
}

// injectSignature
// handleSignatureBeforeRequest 在请求发送前进行签名
func (c *Client) handleSignatureBeforeRequest(gc *gclient.Client, r *http.Request) (*gclient.Response, error) {
	err := c.signatureRequest(r)
	if err != nil {
		return nil, err
	}
	return gc.Next(r)
}

func (c *Client) signatureRequest(r *http.Request) error {
	content := []byte("")
	if r.Method == http.MethodPost {
		v := r.Header.Get("Content-Type")
		if strings.Contains(v, "application/json") {
			content, _ = io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(content))
			r.ContentLength = int64(len(content))
		} else if !strings.Contains(v, "multipart/form-data") {
			bodyBytes, _ := io.ReadAll(r.Body)
			if len(bodyBytes) > 0 {
				// 注入签名相关参数，修改Request原有的提交参数 injectSignature
				form := c.parseForm(string(bodyBytes))
				content = []byte(encodeURLParams(form))
				newBody := formatURLParam(form)
				r.Body = io.NopCloser(bytes.NewBuffer([]byte(newBody)))
				r.ContentLength = int64(len(newBody))
			}
		}
	}
	header := r.Header
	header.Set(consts.HeaderAppKey, c.AppKey)
	header.Set(consts.HeaderContentSha256, fmt.Sprintf("%x", sha256.Sum256(content)))
	header.Set(consts.HeaderRequestID, c.getRequestID(r.Context()))
	authorization, err := c.authorization(r.Context(), r.Method, r.URL.Path, r.URL.RawQuery, header)
	if err != nil {
		return fmt.Errorf("generate authorization err:%s", err.Error())
	}
	header.Set(consts.HeaderAuthorization, authorization)
	return nil
}

// handleVerifyAfterRequestDone 在请求响应后将进行验签
func (c *Client) handleVerifyAfterRequestDone(gc *gclient.Client, r *http.Request) (*gclient.Response, error) {
	resp, err := gc.Next(r)
	if err != nil {
		return resp, err
	}
	if err = c.verifyResponse(resp.Response); err != nil {
		return resp, err
	}
	return resp, err
}

func (c *Client) verifyResponse(res *http.Response) error {
	return c.validator.Validate(res.Request.Context(), res, []byte(""))
}

// 鉴权请求Header
func (c *Client) authorization(ctx context.Context, method, path, query string, header http.Header) (string, error) {
	var (
		signedHeaders = strings.Join(headers, ";")
		headerString  = c.canonicalHeaders(header)
		timestamp     = nowFunc().Format(ISO8601)
		authString    = strings.Join([]string{"yop-auth-v3", c.AppKey, timestamp, c.expiredSeconds}, "/")
	)
	path = strings.TrimPrefix(path, "/yop-center")
	query = encodeURLParams(c.parseForm(query))
	_str := fmt.Sprintf("%s\n%s\n%s\n%s\n%s", authString, method, path, query, headerString)
	sign, err := c.signer.Sign(ctx, _str)
	if err != nil {
		return "", err
	}
	return "YOP-RSA2048-SHA256 " + strings.Join([]string{authString, signedHeaders, sign}, "/"), nil
}

func (c *Client) parseForm(form string) map[string]any {
	if form == "" {
		return nil
	}
	formMap := make(map[string]any)
	for _, item := range strings.Split(form, "&") {
		array := strings.Split(item, "=")
		if len(array) == 2 {
			formMap[array[0]] = array[1]
		}
	}
	return formMap
}

func (c *Client) canonicalHeaders(header http.Header) string {
	var headerStrings []string
	for _, h := range headers {
		headerStrings = append(headerStrings, h+":"+header.Get(h))
	}
	return strings.Join(headerStrings, "\n")
}

// encodeURLParams ("bar=baz&foo=quux") sorted by key.
func encodeURLParams(bm map[string]any) string {
	if bm == nil {
		return ""
	}
	var (
		buf  strings.Builder
		keys []string
	)
	for k := range bm {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v := gconv.String(bm[k]); v != "" {
			buf.WriteString(k)
			buf.WriteByte('=')
			buf.WriteString(yopNormalize(v))
			buf.WriteByte('&')
		}
	}
	if buf.Len() <= 0 {
		return ""
	}
	return buf.String()[:buf.Len()-1]
}

// formatURLParam 对 value 有双重编码
func formatURLParam(body map[string]any) (urlParam string) {
	var (
		buf  strings.Builder
		keys []string
	)
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := body[k].(string)
		if !ok {
			v = gconv.String(body[k])
		}
		if v != "" {
			buf.WriteString(k)
			buf.WriteByte('=')
			buf.WriteString(url.QueryEscape(yopNormalize(v)))
			buf.WriteByte('&')
		}
	}
	if buf.Len() <= 0 {
		return ""
	}
	return buf.String()[:buf.Len()-1]
}

// yopNormalize 转换 + 为 %20
func yopNormalize(value string) string {
	return strings.ReplaceAll(value, "+", "%20")
}
