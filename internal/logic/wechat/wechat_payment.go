package wechat

import (
	"context"
	"fmt"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/payment"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao/global"
)

type sPaymentWechat struct{}

func init() {
}

func NewWechatPayment() *sPaymentWechat {
	return &sPaymentWechat{}
}

func (s *sPaymentWechat) Instance(ctx context.Context) (*payment.Payment, error) {
	pay := g.Cfg("wechat").MustGet(ctx, "payment").MapStrStr()
	debug := g.Cfg("wechat").MustGet(ctx, "payment.debug", false).Bool()
	sandbox := g.Cfg("wechat").MustGet(ctx, "payment.sandbox", false).Bool()
	notifyURL := fmt.Sprintf("https://%s%s", global.BuyerDomain, "/b/v1/pay/wechat/notify/callback")

	c := newCacheWithContext(ctx, g.Redis())
	logDriver := newLoggerWithContext(ctx)

	app, err := payment.NewPayment(&payment.UserConfig{
		AppID:       pay["appid"],       // 小程序、公众号或者企业微信的appid
		MchID:       pay["mchId"],       // 商户号 appID
		MchApiV3Key: pay["mchApiV3Key"], // 微信V3接口调用必填
		Key:         pay["key"],         // 微信V2接口调用必填
		CertPath:    pay["certPath"],    // 商户后台支付的Cert证书路径
		KeyPath:     pay["keyPath"],     // 商户后台支付的Key证书路径
		SerialNo:    pay["serialNo"],    // 商户支付证书序列号
		NotifyURL:   notifyURL,
		HttpDebug:   debug,
		Debug:       debug,
		Sandbox:     sandbox,
		Log:         payment.Log{Driver: logDriver},
		Cache:       c,
	})
	return app, err
}
