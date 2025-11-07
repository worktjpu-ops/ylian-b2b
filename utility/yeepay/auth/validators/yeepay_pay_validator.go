package validators

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"yinglianai.com/utility/yeepay/auth"
)

const yopPayPubKey = "yop_pub_key"

type yopPayValidator struct {
	verifier auth.Verifier
}

type yopPayHeader struct {
	RequestID     string
	Signature     string
	ContentSha256 string
	Serial        string
}

func (v *yopPayValidator) validateHTTPMessage(ctx context.Context, header http.Header, body []byte) error {
	if v.verifier == nil {
		return fmt.Errorf("you must init Validator with Verifier")
	}

	headerArgs, err := getPayHeader(ctx, header)
	if err != nil {
		return err
	}
	// todo 修改 key
	if err := v.verifier.Verify(ctx, yopPayPubKey, string(body), headerArgs.Signature); err != nil {
		return fmt.Errorf(
			"validate verify fail serial=[%s] request-id=[%s] err=%w",
			headerArgs.Serial, headerArgs.RequestID, err,
		)
	}
	return nil
}

func (v *yopPayValidator) getAcceptSerial(_ context.Context) (string, error) {
	return yopPayPubKey, nil
}

// getPayHeader 从 http.Header 中获取 yopPayHeader 信息
func getPayHeader(_ context.Context, header http.Header) (yopPayHeader, error) {
	requestID := strings.TrimSpace(header.Get("x-yop-request-id"))

	getHeaderString := func(key string) (string, error) {
		val := strings.TrimSpace(header.Get(key))
		if val == "" {
			return "", fmt.Errorf("key `%s` is empty in header, request-id=[%s]", key, requestID)
		}
		return val, nil
	}

	ret := yopPayHeader{
		RequestID: requestID,
	}

	// 可能为空
	ret.Signature, _ = getHeaderString("x-yop-sign")

	ret.ContentSha256, _ = getHeaderString("x-yop-content-sha256")

	return ret, nil
}
