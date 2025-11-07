package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
	"go.opentelemetry.io/otel/trace"
	"yinglianai.com/internal/consts"
	mycasbin "yinglianai.com/internal/custom/casbin"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility"
	"yinglianai.com/utility/code"
)

type (
	sMiddleware struct {
		e               *casbin.Enforcer
		RemoteIPHeaders []string // RemoteIPHeaders 用于获取客户端 IP 的列表
		trustedProxies  []string
		trustedCIDRs    []*net.IPNet
	}
)

const unauthorized = "unauthorized" // 未授权

func init() {
	service.RegisterMiddleware(New())
}

func New() *sMiddleware {
	return &sMiddleware{
		RemoteIPHeaders: []string{"X-Forwarded-For", "X-Real-IP"},
		trustedProxies:  []string{"0.0.0.0/0", "::/0"},
		trustedCIDRs:    defaultTrustedCIDRs,
	}
}

// I18N I18N
func (s *sMiddleware) I18N(r *ghttp.Request) {
	//r.SetCtx(gi18n.WithLanguage(r.Context(), r.GetString("source_lang", "zh-CN")))

	r.Middleware.Next()
}

// Ctx injects custom business context variable into context of current request.
func (s *sMiddleware) Ctx(r *ghttp.Request) {
	wechatAppId := r.GetHeader("Wechat-App-Id")
	if wechatAppId != "" {
		r.SetCtxVar(consts.ContextWechatAppId, wechatAppId)
	}
	service.BizCtx().Init(r, &model.Context{})

	//gwt 信息解码存入，方便直接读取使用
	tokenHeader, _ := g.Cfg("jwt").Get(r.GetCtx(), "jwt.tokenHeader", "Authorization")
	tokenPrefix, _ := g.Cfg("jwt").Get(r.GetCtx(), "jwt.tokenPrefix", "Bearer ")
	token := r.GetHeader(tokenHeader.String())
	token = gstr.Trim(gstr.Replace(token, tokenPrefix.String(), ""))

	if token == "" {
		r.Middleware.Next()
		return
	}
	claim, err := utility.ParseAccessToken(r.GetCtx(), token)
	if err != nil {
		r.Response.WriteHeader(http.StatusUnauthorized)
		r.SetError(gerror.NewCode(code.AuthTokenExpire))
		return
	}
	// todo claim.UserSalt读取用户信息，查看UserSalt是否变更，变更则失效
	clientId := uint(0)
	if strings.HasPrefix(r.RequestURI, "/manage") {
		clientId = 1
	} else {
		if strings.HasPrefix(r.RequestURI, "/front/account/user/info") {
			clientId = 1
		}
	}

	// todo 读取其它信息，存入
	service.BizCtx().SetUser(r.Context(), &model.ContextUser{
		UserId:       claim.UserId,
		UserAccount:  claim.UserAccount,
		UserNickname: claim.UserNickname,
		UserSalt:     claim.UserSalt,
		UserType:     claim.UserType,
		RoleId:       claim.RoleId,
		StoreId:      claim.StoreId,
		StoreGroupId: claim.StoreGroupId,
		StoreType:    claim.StoreType,
		ClientId:     clientId,
		OpenId:       claim.OpenId,
		SessionKey:   claim.SessionKey,
	})
	service.BizCtx().SwitchStore(r.Context())
	// Continue execution of next middleware.
	r.Middleware.Next()
}

// Auth validates the request to allow only signed-in users visit.
func (s *sMiddleware) Auth(_ context.Context) ghttp.HandlerFunc {
	s.e = mycasbin.DefaultCasbin()

	return s.checkAuth
}

// BindShareCode 绑定分享码
func (s *sMiddleware) BindShareCode(r *ghttp.Request) {
	ctx := r.Context()
	err := service.StoreShareCode().BindAccess(ctx, service.BizCtx().GetUserId(ctx), service.BizCtx().GetStoreId(ctx), "access")
	if err != nil {
		g.Log().Error(r.Context(), err)
	}
	r.Middleware.Next()
}

// CORS allows Cross-origin resource sharing.
func (s *sMiddleware) CORS(r *ghttp.Request) {
	r.Response.CORSDefault()
	r.Middleware.Next()
}

// NeverDoneCtx
func (s *sMiddleware) NeverDoneCtx(r *ghttp.Request) {
	r.SetCtx(r.GetNeverDoneCtx())
	r.Middleware.Next()
}

func (s *sMiddleware) checkAuth(r *ghttp.Request) {
	noPermRespond := func() {
		r.Response.WriteHeader(http.StatusForbidden)
		r.SetError(gerror.NewCode(code.AuthNoPermission))
	}
	// 白名单的放通
	ok, _ := s.e.Enforce(unauthorized, r.Request.URL.Path)
	if ok {
		r.Middleware.Next()
		return
	}
	v := service.BizCtx().Get(r.GetCtx())
	if v == nil || v.User == nil {
		// 分享码放通
		share, errStoreShareCode := service.StoreShareCode().GetStoreIdFromCtx(r.Context())
		if share != nil && errStoreShareCode == nil {
			obj := r.Request.URL.Path
			if obj == "/b/v1/pt/productGroup/tree" || obj == "/b/v1/pt/productTag/list" || obj == "/b/v1/shop/buyer/sellerInfo" || obj == "/b/v1/pt/spu/list" {
				r.Middleware.Next()
				return
			}
		}
		r.Response.WriteHeader(http.StatusUnauthorized)
		r.SetError(gerror.NewCode(code.AuthNeedLogin))
		return
	}
	permissions := service.BizCtx().GetPermissions(r.GetCtx())
	_, span := gtrace.NewSpan(r.GetCtx(), "Authenticate")
	span.AddEvent("authenticate", trace.WithAttributes(
		semconv.EnduserID(gconv.String(v.User.UserId)),
		attribute.String("user.id", gconv.String(v.User.UserId)),
		attribute.String("store.id", gconv.String(v.User.StoreId)),
	))
	span.End()

	if !g.IsEmpty(permissions) {
		obj := r.Request.URL.Path
		for _, sub := range permissions {
			ok2, err := s.e.Enforce(sub, obj)
			if err != nil {
				g.Log().Error(r.Context(), "enforce error", err)
				noPermRespond()
				return
			}
			if ok2 {
				r.Middleware.Next()
				return
			}
		}
	}
	noPermRespond()
	return
}

// MiddlewareHandlerResponse is the default middleware handling handler response object and its error.
func (s *sMiddleware) MiddlewareHandlerResponse(r *ghttp.Request) {
	r.Middleware.Next()

	// There's custom buffer content, it then exits current handler.
	if r.Response.BufferLength() > 0 {
		return
	}

	var (
		status = 250
		res    = r.GetHandlerResponse()
	)

	eCode, msg := getCodeAndMsg(r)
	r.Response.WriteJson(model.DefaultHandlerResponse{
		Code:    eCode.Code(),
		Message: msg,
		Data:    res,
		Status:  status,
	})
}

func (s *sMiddleware) MiddlewareErrorHandler(r *ghttp.Request) {
	//defer func() {
	//	if err := recover(); err != nil {
	//		r.Response.WriteJson(g.Map{
	//			"code":    500,
	//			"message": "Internal Server Error",
	//			"data":    nil,
	//			"error":   fmt.Sprintf("%v", err),
	//		})
	//	}
	//}()

	r.Middleware.Next()
	if err := r.GetError(); err != nil {
		// 记录到自定义错误日志文件
		//g.Log("exception").Error(r.GetCtx(), err)

		eCode, msg := getCodeAndMsg(r)
		//返回固定的友好信息
		r.Response.ClearBuffer()
		//r.Response.Writeln("服务器居然开小差了，请稍后再试吧！")
		r.Response.WriteJsonExit(model.DefaultHandlerResponse{
			Code:    eCode.Code(),
			Message: gstr.Replace(msg, "exception recovered: ", ""),
			Data:    nil,
			Status:  250,
		})
	}
}

func getCodeAndMsg(r *ghttp.Request) (gcode.Code, string) {

	var (
		msg   string
		err   = r.GetError()
		eCode = gerror.Code(err)
	)

	if err != nil {
		if eCode == gcode.CodeNil {
			eCode = gcode.CodeInternalError
		}
		msg = gerror.Current(err).Error()
		if eCode.Code() == gcode.CodeDbOperationError.Code() {
			msg = "服务器繁忙，请稍后再试吧"
		}
		if eCode.Code() == code.AuthTokenExpire.Code() {
			r.Response.WriteHeader(http.StatusUnauthorized)
		}
		g.Log().Debugf(r.GetCtx(), "MiddlewareHandlerResponse code:%v,err:%v", eCode, err)
	} else if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
		msg = http.StatusText(r.Response.Status)
		switch r.Response.Status {
		case http.StatusNotFound:
			eCode = gcode.CodeNotFound
		case http.StatusForbidden:
			eCode = gcode.CodeNotAuthorized
		default:
			eCode = gcode.CodeUnknown
		}
	} else {
		eCode = gcode.CodeOK
		msg = eCode.Message()
	}

	return eCode, msg
}
