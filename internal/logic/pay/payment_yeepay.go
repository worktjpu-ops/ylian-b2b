package pay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/yeepay"
	yopconsts "yinglianai.com/utility/yeepay/consts"
	"yinglianai.com/utility/yeepay/trace"
)

type sPaymentYop struct {
	wxMerchantNo string
}

func init() {
	service.RegisterPaymentYop(NewPaymentYop())
	trace.RegisterRecordObserver(func(ctx context.Context, history *entity.YopHistory) {
		marshal, _ := json.Marshal(history)
		g.Log("yop").Infof(ctx, "yop trace: %s", string(marshal))
	})
	trace.RegisterRecordObserver(func(ctx context.Context, history *entity.YopHistory) {
		_, err := dao.YopHistory.Ctx(ctx).FieldsEx(dao.YopHistory.Columns().Pid).Insert(history)
		if err != nil {
			g.Log("yop").Errorf(ctx, "yop trace err: %v", err)
		}
	})
}

func NewPaymentYop() *sPaymentYop {
	return &sPaymentYop{wxMerchantNo: gcmd.GetOptWithEnv("wx.merchant.no").String()}
}

// GetClient 初始化易宝客户端并做配置
func (s *sPaymentYop) GetClient(ctx context.Context) (client *yeepay.Client, err error) {
	appKey := g.Cfg("pay").MustGet(ctx, "yop.appKey").String()
	priKey := g.Cfg("pay").MustGet(ctx, "yop.priKey").String()
	wxMerchantNo := g.Cfg("pay").MustGet(ctx, "yop.wxMerchantNo").String()
	// 环境变量优先级比这个配置更高
	if s.wxMerchantNo == "" && wxMerchantNo != "" {
		s.wxMerchantNo = wxMerchantNo
	}
	//yopPubKey := g.Cfg("pay").MustGet(ctx, "yop.yopPubKey").String()
	client, err = yeepay.NewClientFromString(appKey, priKey)
	if err != nil {
		return nil, err
	}
	return
}

func (s *sPaymentYop) parentMerchantNo(ctx context.Context) string {
	return g.Cfg("pay").MustGet(ctx, "yop.appNo").String()
}

func (s *sPaymentYop) merchantNo(ctx context.Context) string {
	key := "yop.appNo"
	//if !gmode.IsProduct() {
	//	key = "yop.testNo"
	//}
	return g.Cfg("pay").MustGet(ctx, key).String()
}

// AggPayTutelage 易宝聚合支付，非自己的小程序跳转
func (s *sPaymentYop) AggPayTutelage(ctx context.Context, bm map[string]any) (*model.AggPayTutelageOutput, error) {
	tradeNo, ok := bm["orderId"].(string)
	if !ok {
		return nil, gerror.NewCode(gcode.New(http.StatusBadRequest, "订单号不能为空", nil))
	}

	bm["parentMerchantNo"] = s.parentMerchantNo(ctx)
	bm["merchantNo"] = s.merchantNo(ctx)
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	bm["expiredTime"] = time.Now().Add(orderAutoCancelTime).Format(time.DateTime) // 订单截止时间
	channelSpecifiedInfo := g.Map{}
	if info, exist := bm["channelSpecifiedInfo"]; exist {
		channelSpecifiedInfo = info.(map[string]any)
	}
	if bm["channel"] == yopconsts.PayChannelWechat && s.wxMerchantNo != "" {
		channelSpecifiedInfo["reportMerchantNo"] = s.wxMerchantNo
	}
	bm["channelSpecifiedInfo"] = channelSpecifiedInfo
	// 查询缓存中是否存在预支付交易号,易宝不允许同一个订单号有多个支付
	cache := gcache.NewAdapterRedis(g.Redis())
	cacheKey := fmt.Sprintf("pay:order:PrePayTn:%s:%s:%s", bm["payWay"], bm["channel"], tradeNo)
	val, cacheErr := cache.GetOrSetFuncLock(ctx, cacheKey, func(ctx context.Context) (value interface{}, err error) {
		payRes, err := s.aggPayTutelage(ctx, bm)
		if err != nil {
			return nil, err
		}
		out := &model.AggPayTutelageOutput{
			PrePayTn: payRes.PrePayTn,
		}
		return gconv.String(out), nil
	}, orderAutoCancelTime)
	if cacheErr != nil {
		return nil, cacheErr
	}
	var out *model.AggPayTutelageOutput
	varErr := val.Struct(&out)
	return out, varErr
}

func (s *sPaymentYop) aggPayTutelage(ctx context.Context, bm map[string]any) (out *yeepay.AggPayTutelagePrePayRes, err error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	if _, exist := bm["AggPayPrePay"]; !exist {
		out, err = client.AggPayTutelagePrePay(ctx, bm)
	} else {
		delete(bm, "AggPayPrePay")
		var out1 *yeepay.AggPayPrePayRes
		out1, err = client.AggPayPrePay(ctx, bm)
		if err == nil {
			out = &yeepay.AggPayTutelagePrePayRes{AggPayPrePayRes: out1}
		}
	}

	if err != nil {
		glog.Error(ctx, "AggPayTutelagePrePay:", err)
		if out != nil && out.Code == "00201" {
			return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "重复下单失败", nil))
		}
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	return out, nil
}

// BankTransferPay 易宝银行转账支付
func (s *sPaymentYop) BankTransferPay(ctx context.Context, bm map[string]any) (*model.BankTransferPayOutput, error) {
	tradeNo, ok := bm["orderId"].(string)
	if !ok {
		return nil, gerror.NewCode(gcode.New(http.StatusBadRequest, "订单号不能为空", nil))
	}

	bm["parentMerchantNo"] = s.parentMerchantNo(ctx)
	bm["merchantNo"] = s.merchantNo(ctx)
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	bm["expiredTime"] = time.Now().Add(orderAutoCancelTime).Format(time.DateTime) // 订单截止时间

	// 查询缓存中是否存在预支付交易号,易宝不允许同一个订单号有多个支付
	cache := gcache.NewAdapterRedis(g.Redis())
	cacheKey := fmt.Sprintf("pay:order:BankTransfer:%s", tradeNo)
	val, cacheErr := cache.GetOrSetFuncLock(ctx, cacheKey, func(ctx context.Context) (value interface{}, err error) {
		out, err := s.bankTransferPay(ctx, bm)
		if err != nil {
			return nil, err
		}
		return gconv.String(out), nil
	}, orderAutoCancelTime)
	if cacheErr != nil {
		return nil, cacheErr
	}

	out := &model.BankTransferPayOutput{}
	if err := val.Struct(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *sPaymentYop) bankTransferPay(ctx context.Context, bm map[string]any) (*model.BankTransferPayOutput, error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}

	res, err := client.BankTransferPay(ctx, bm)
	if err != nil {
		glog.Error(ctx, "BankTransferPay:", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	out := &model.BankTransferPayOutput{}
	err = gconv.Scan(res, out, map[string]string{
		"ReceiveName":      "receive_name",
		"ReceiveAccountNo": "receive_account_no",
		"AccountName":      "account_name",
		"AreaInfo":         "area_info",
		"Amount":           "amount",
		"UniqueOrderNo":    "unique_order_no",
		"PayStatus":        "pay_status",
		"RemitRemarkCode":  "remit_remark_code",
	})
	return out, err
}

// OpenAccountBook 开通氢钱包
func (s *sPaymentYop) OpenAccountBook(ctx context.Context, accountNo string) (string, error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	bm := make(map[string]any)
	bm["parentMerchantNo"] = s.parentMerchantNo(ctx)
	bm["merchantNo"] = s.merchantNo(ctx)
	bm["merchantAccountBookNo"] = accountNo
	accountBook, err := client.OpenAccountBook(ctx, bm)
	if err != nil {
		glog.Error(ctx, "OpenAccountBook:", err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误，请联系客服", nil))
	}
	if accountBook.Status != "SUCCESS" {
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "开通钱包失败，请联系客服", nil))
	}
	return accountBook.YpAccountBookNo, nil
}

// AccountBookPayOrder 氢钱包支付
func (s *sPaymentYop) AccountBookPayOrder(ctx context.Context, bm map[string]any) (string, error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}

	bm["parentMerchantNo"] = s.parentMerchantNo(ctx)
	bm["merchantNo"] = s.merchantNo(ctx)

	orderInfo, ok := bm["orderInfo"].(map[string]any)
	if !ok {
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "异常订单信息", nil))
	}
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	orderInfo["expiredTime"] = time.Now().Add(orderAutoCancelTime).Format(time.DateTime) // 订单截止时间

	accountBookPay, err := client.AccountBookPayOrder(ctx, bm)
	if err != nil {
		glog.Error(ctx, "AccountBookPayOrder:", err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	if accountBookPay.OrderStatus != "SUCCESS" {
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "支付失败，请联系客服", nil))
	}

	return accountBookPay.UniqueOrderNo, nil

}

// UploadFileFromUrl 从 url 中下载文件并上传到易宝
func (s *sPaymentYop) UploadFileFromUrl(ctx context.Context, u string) (string, error) {
	basename := filepath.Base(u)
	ctx, span := gtrace.NewSpan(ctx, u)
	resp, err := g.Client().SetTimeout(time.Minute).Client.Get(u)
	if err != nil {
		g.Log().Info(ctx, "download file error:", u, err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "读取文件失败，请稍后再试", nil))
	}
	span.End()
	defer func() { _ = resp.Body.Close() }()

	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	upload, err := client.MerchantUploadFile(ctx, basename, resp.Body)
	if err != nil {
		glog.Error(ctx, "MerchantUploadFile:", err)
		return "", gerror.NewCode(gcode.New(http.StatusInternalServerError, "处理文件失败，请稍后再试", nil))
	}
	return upload.MerQualUrl, nil
}
