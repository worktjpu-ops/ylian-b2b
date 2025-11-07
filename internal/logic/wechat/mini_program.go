package wechat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/contract"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/models"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/miniProgram"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/miniProgram/urlScheme/request"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sMiniProgram struct{}

type warpMiniProgram struct {
	*miniProgram.MiniProgram
	baseClient *kernel.BaseClient
}

func init() {
	service.RegisterMiniProgram(NewMiniProgram())
}

func NewMiniProgram() *sMiniProgram {
	return &sMiniProgram{}
}

func (s *sMiniProgram) AppId(ctx context.Context) string {
	value := ctx.Value(consts.ContextWechatAppId)
	if value != nil {
		return value.(string)
	}
	return g.Cfg("wechat").MustGet(ctx, "miniProgram.default").String()
}

func (s *sMiniProgram) MchAppKey(ctx context.Context, appId ...string) string {
	if len(appId) == 0 || appId[0] == "" {
		appId = []string{s.AppId(ctx)}
	}
	appKey, err := g.Cfg("wechat").Get(ctx, fmt.Sprintf(`miniProgram.%s.b2b.appKey`, appId[0]))
	if err != nil || appKey == nil {
		return ""
	}
	return appKey.String()
}

func (s *sMiniProgram) sandboxAppKey(ctx context.Context) string {
	return g.Cfg("wechat").MustGet(ctx, "miniProgram.b2b.sandboxAppKey").String()
}

func (s *sMiniProgram) isSandbox(ctx context.Context) bool {
	return g.Cfg("wechat").MustGet(ctx, "miniProgram.b2b.sandbox").Bool()
}

func (s *sMiniProgram) env(ctx context.Context) int {
	if s.isSandbox(ctx) {
		return 1 // 沙箱环境
	}
	return 0 // 现网环境
}

func (s *sMiniProgram) mcgId(ctx context.Context) string {
	return g.Cfg("wechat").MustGet(ctx, "miniProgram.b2b.mchId").String()
}

func (s *sMiniProgram) instance(ctx context.Context) (*warpMiniProgram, error) {
	appID := s.AppId(ctx)

	appSecret := g.Cfg("wechat").MustGet(ctx, fmt.Sprintf("miniProgram.%s.secret", appID)).String()
	token := g.Cfg("wechat").MustGet(ctx, fmt.Sprintf("miniProgram.%s.token", appID)).String()
	aesKey := g.Cfg("wechat").MustGet(ctx, fmt.Sprintf("miniProgram.%s.aesKey", appID)).String()
	httpDebug := g.Cfg("wechat").MustGet(ctx, fmt.Sprintf("miniProgram.%s.httpDebug", appID), false).Bool()
	debug := g.Cfg("wechat").MustGet(ctx, fmt.Sprintf("miniProgram.%s.debug", appID), false).Bool()

	b2bAppKey := s.MchAppKey(ctx)

	c := newCacheWithContext(ctx, g.Redis())
	logDriver := newLoggerWithContext(ctx)

	app, err := miniProgram.NewMiniProgram(&miniProgram.UserConfig{
		AppID:  appID,
		Secret: appSecret,
		Token:  token,
		AESKey: aesKey,

		AppKey:          b2bAppKey,
		StableTokenMode: true,

		Log:       miniProgram.Log{Driver: logDriver},
		Cache:     c,
		Http:      miniProgram.Http{Transport: myTransport},
		HttpDebug: httpDebug,
		Debug:     debug,
	})
	if err != nil {
		return nil, err
	}

	app.AccessToken.SetCacheKey(fmt.Sprintf("access_token:%s", appID))

	cli := func(v kernel.ApplicationInterface) *kernel.ApplicationInterface { return &v }(app)
	baseClient, err := kernel.NewBaseClient(cli, nil)

	return &warpMiniProgram{
		MiniProgram: app,
		baseClient:  baseClient,
	}, err
}

func (s *sMiniProgram) Login(ctx context.Context, code string) (*model.WechatLoginOutput, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}
	session, err := instance.Auth.Session(ctx, code)
	if err != nil {
		return nil, err
	}
	if session.ErrCode != 0 {
		return nil, gerror.New(session.ErrMsg)
	}
	return &model.WechatLoginOutput{
		OpenID:     session.OpenID,
		SessionKey: session.SessionKey,
		UnionID:    session.UnionID,
	}, nil
}

func (s *sMiniProgram) GetPhoneNumber(ctx context.Context, code string) (*model.WechatGetNumberOutput, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}
	res, err := instance.PhoneNumber.GetUserPhoneNumber(ctx, code)
	if err != nil {
		return nil, err
	}
	if res.ErrCode != 0 {
		return nil, gerror.New(res.ErrMsg)
	}
	return &model.WechatGetNumberOutput{
		PhoneNumber:     res.PhoneInfo.PhoneNumber,
		PurePhoneNumber: res.PhoneInfo.PurePhoneNumber,
		CountryCode:     res.PhoneInfo.CountryCode,
	}, nil
}

// VerifyURL 验证配置 url
func (s *sMiniProgram) VerifyURL(ctx context.Context) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}
	r := g.RequestFromCtx(ctx)
	_, err = instance.Server.Validate(r.Request)
	if err != nil {
		return err
	}
	return nil
}

// CallbackNotify 小程序通知回调
func (s *sMiniProgram) CallbackNotify(ctx context.Context, req *http.Request, w io.Writer) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	rs, err := instance.Server.Notify(req, func(event contract.EventInterface) interface{} {
		switch event.GetMsgType() {
		case models.CALLBACK_MSG_TYPE_EVENT:
		default:
			g.Log("wechat").Warningf(ctx, "unknown type: %s content %s", event.GetMsgType(), string(event.GetContent()))
		}
		return kernel.SUCCESS_EMPTY_RESPONSE
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, rs.Body)
	return err
}

func (s *sMiniProgram) handelEvent(ctx context.Context, event contract.EventInterface) (err error) {
	switch event.GetEvent() {
	case "retail_pay_notify": // 零售交易通知
		in := &model.WechatB2bPayNotifyInput{
			Content: event.GetContent(),
		}
		err = json.Unmarshal(event.GetContent(), &in)
		if err != nil {
			return err
		}
		err = s.handelB2bPayNotify(ctx, in)
		if err != nil {
			return err
		}
	default:
		g.Log("wechat").Warningf(ctx, "unknown type: %s content %s", event.GetMsgType(), string(event.GetContent()))
	}
	return nil
}

func (s *sMiniProgram) CheckSession(ctx context.Context, openId string, sessionKey string) (bool, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return false, err
	}
	res, err := instance.Auth.CheckSession(ctx, openId, sessionKey)
	if err != nil {
		return false, err
	}
	return res.ErrCode == 0, nil
}

func (s *sMiniProgram) GenerateURLScheme(ctx context.Context, in *model.WechatGenerateURLSchemeInput) (string, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return "", err
	}
	res, err := instance.URLScheme.Generate(ctx, &request.URLSchemeGenerate{
		JumpWxa: &request.JumpWxa{
			Path:       in.Path,
			Query:      in.Query,
			EnvVersion: in.EnvVersion,
		},
		IsExpire:       true,
		ExpireType:     0,
		ExpireTime:     0,
		ExpireInterval: 0,
	})
	if err != nil {
		return "", err
	}
	if res.ErrCode != 0 {
		return "", gerror.New(res.ErrMsg)
	}
	return res.OpenLink, nil
}
