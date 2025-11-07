package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

type Webhook interface {
	Send(ctx context.Context, content string) error
}

type FeishuHook struct {
	HookUrl string
	Secret  string
}

func (h *FeishuHook) genSign(secret string, timestamp int64) (string, error) {
	//timestamp + key 做sha256, 再进行base64 encode
	stringToSign := fmt.Sprintf("%v", timestamp) + "\n" + secret

	var data []byte
	hm := hmac.New(sha256.New, []byte(stringToSign))
	_, err := hm.Write(data)
	if err != nil {
		return "", err
	}

	signature := base64.StdEncoding.EncodeToString(hm.Sum(nil))
	return signature, nil
}

func (h *FeishuHook) Send(ctx context.Context, content string) error {
	timestamp := time.Now().Unix()
	sign, err := h.genSign(h.Secret, timestamp)
	if err != nil {
		return gerror.Newf("gen sign error: %w", err)
	}
	data := g.Map{
		"msg_type":  "text",
		"sign":      sign,
		"timestamp": strconv.FormatInt(timestamp, 10),
		"content": g.Map{
			"text": content,
		},
	}
	res := g.Client().PostContent(ctx, h.HookUrl, data)
	glog.Debug(ctx, res)
	return nil
}

func NewHook() *FeishuHook {
	return &FeishuHook{
		HookUrl: "https://open.feishu.cn/open-apis/bot/v2/hook/15c0ee6d-95e5-4ac1-a3ae-8d8fbce57f00",
		Secret:  "2I0Un0fAj1B5LXYdUDoNjd",
	}
}
