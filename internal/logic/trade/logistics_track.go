package trade

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sLogisticsTrack struct{}

func init() {
	service.RegisterLogisticsTrack(NewLogisticsTrack())
}

func NewLogisticsTrack() *sLogisticsTrack {
	return &sLogisticsTrack{}
}

// Get 物流追踪
func (s *sLogisticsTrack) getOrderLogistics(ctx context.Context, logisticId string) (*entity.OrderLogistics, error) {
	l, err := service.OrderLogistics().Get(ctx, logisticId)
	if err != nil {
		return nil, err
	}
	if model.DeliveryTypeEnum(l.DeliveryTypeId) != consts.DeliveryTypeExpress {
		return nil, gerror.New("非快递物流信息")
	}
	return l, nil
}

// Get 物流追踪
func (s *sLogisticsTrack) Get(ctx context.Context, logisticId string) (*model.LogisticsTrackOutput, error) {
	l, err := s.getOrderLogistics(ctx, logisticId)
	if err != nil {
		return nil, err
	}

	// 先查表
	out, errLogisticsMapPoll := s.getFromLogisticsMapPoll(ctx, l)
	if errLogisticsMapPoll != nil {
		g.Log().Errorf(ctx, "getFromLogisticsMapPoll error: %s", errLogisticsMapPoll)
		return nil, gerror.Newf("物流信息查询失败，请稍后重试")
	}
	if out != nil {
		return out, nil
	}

	// 查不到再请求
	errTx := dao.LogisticsMapPoll.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := s.synUpdateLogisticsMapPoll(ctx, l); err != nil {
			return err
		}
		return nil
	})
	if errTx != nil {
		g.Log().Errorf(ctx, "synUpdateLogisticsMapPoll error: %s", errTx)
		return nil, gerror.Newf("物流信息查询失败，请稍后重试")
	}

	// 再查表
	out, errLogisticsMapPoll = s.getFromLogisticsMapPoll(ctx, l)
	if errLogisticsMapPoll != nil {
		g.Log().Errorf(ctx, "getFromLogisticsMapPoll error: %s", errLogisticsMapPoll)
		return nil, gerror.Newf("物流信息查询失败，请稍后重试")
	}
	if out == nil {
		return nil, gerror.Newf("物流信息查询失败，请稍后重试")
	}
	return out, nil
}

// getFromLogisticsMapPoll 查询地图轨迹推送表
func (s *sLogisticsTrack) getFromLogisticsMapPoll(ctx context.Context, l *entity.OrderLogistics) (*model.LogisticsTrackOutput, error) {
	res, err := service.LogisticsMapPoll().Get(ctx, l.LogisticId)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}

	out := &model.LogisticsTrackOutput{
		Data:      make([]*model.LogisticsTrackDataVo, 0),
		RouteInfo: model.Kd100MapTrackRouteInfo{},
	}
	if err := gconv.Scan(res, &out); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(res.Data), &out.Data); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(res.RouteInfo), &out.RouteInfo); err != nil {
		return nil, err
	}

	express, errExpressBase := service.ExpressBase().Find(ctx, &do.ExpressBaseListInput{
		Where: do.ExpressBase{ExpressPinyin100: res.Com},
	})
	if errExpressBase != nil {
		return nil, errExpressBase
	}
	if express != nil {
		out.Express = express[0]
	}

	orderDeliveryAddress, errOrderDeliveryAddress := service.OrderDeliveryAddress().Find(ctx, &do.OrderDeliveryAddressListInput{
		Where: do.OrderDeliveryAddress{OrderId: l.OrderId},
	})
	if errOrderDeliveryAddress != nil {
		return nil, errOrderDeliveryAddress
	}
	if orderDeliveryAddress != nil {
		out.OrderDeliveryAddress = orderDeliveryAddress[0]
	}
	return out, nil
}

// synUpdateLogisticsMapPoll 实时更新地图轨迹推送表
func (s *sLogisticsTrack) synUpdateLogisticsMapPoll(ctx context.Context, l *entity.OrderLogistics) error {
	resp, errResp, err := s.SynQueryMap(ctx, l.LogisticId)
	if err != nil {
		return err
	}
	if errResp != nil {
		return gerror.Newf("请求失败[%s]:%s", errResp.ReturnCode, errResp.Message)
	}
	if resp.Status != consts.Kd100ReturnCodeQuerySuccess {
		return gerror.Newf("请求失败[%s]:%s", resp.Status, resp.Message)
	}

	in := do.LogisticsMapPoll{}
	if err := gconv.Scan(l, &in); err != nil {
		return err
	}
	if err := gconv.Scan(resp, &in); err != nil {
		return err
	}
	in.Xstatus = consts.Kd100StatusPolling
	if resp.IsCheck == consts.Kd100IsCheckSigned {
		in.Xstatus = consts.Kd100StatusShutdown
	}
	in.Xbillstatus = consts.Kd100BillStatusGot

	if !g.IsEmpty(gconv.String(resp.Data)) {
		in.Data = gconv.String(resp.Data)
	} else {
		in.Data = "[]"
	}
	if !g.IsEmpty(resp.RouteInfo) {
		in.RouteInfo = gconv.String(resp.RouteInfo)
	} else {
		in.RouteInfo = "{}"
	}
	in.Param = gconv.String(resp)

	_, errAdd := service.LogisticsMapPoll().Add(ctx, &in)
	if errAdd != nil {
		return errAdd
	}

	_, errOrderLogisticsEdit := dao.OrderLogistics.EditWhere(ctx,
		&do.OrderLogisticsListInput{Where: do.OrderLogistics{
			LogisticId: l.LogisticId,
		}},
		&do.OrderLogistics{LogisticsState: resp.State},
	)
	if errOrderLogisticsEdit != nil {
		return errOrderLogisticsEdit
	}
	return nil
}

// SynQueryMap 地图轨迹查询
func (s *sLogisticsTrack) SynQueryMap(ctx context.Context, logisticId string) (*model.Kd100MapTrackResp, *model.Kd100RespMsg, error) {
	customerVar := g.Cfg("logistics").MustGet(ctx, "kuaidi100.customer")
	keyVar := g.Cfg("logistics").MustGet(ctx, "kuaidi100.key")
	mapTrackUrlVar := g.Cfg("logistics").MustGet(ctx, "kuaidi100.mapTrackUrl")

	// 构建请求参数
	param := model.Kd100MapTrackParam{
		ResultV2: "4",
		Show:     "0",
		Order:    "desc",
	}
	l, err := s.getOrderLogistics(ctx, logisticId)
	if err != nil {
		return nil, nil, err
	}

	if err := s.injectMapTrackParam(ctx, l, &param); err != nil {
		return nil, nil, err
	}
	paramByte, errMarshal := json.Marshal(param)
	if errMarshal != nil {
		return nil, nil, errMarshal
	}
	g.Log().Debugf(ctx, "[SubscribeMap:%s:%s] Get %s %s", l.OrderId, l.ExpressNum, mapTrackUrlVar.String(), string(paramByte))
	customer := customerVar.String()
	key := keyVar.String()

	sign := s.Md5([]byte(string(paramByte) + key + customer))

	// 将请求参数转换为URL编码
	data := url.Values{}
	data.Set("customer", customer)
	data.Set("sign", sign)
	data.Set("param", string(paramByte))
	encodedData := data.Encode()
	g.Log().Debugf(ctx, "[SubscribeMap:%s:%s] Get %s %s", l.OrderId, l.ExpressNum, mapTrackUrlVar.String(), encodedData)

	resp, err := g.Client().
		SetContentType("application/x-www-form-urlencoded").
		Post(context.Background(), mapTrackUrlVar.String(), encodedData)

	if err != nil {
		g.Log().Errorf(ctx, "[SubscribeMap:%s:%s] Get %s request err: %s", l.OrderId, l.ExpressNum, mapTrackUrlVar.String(), err)
		return nil, nil, gerror.New(fmt.Sprintf("Error creating request: %s", err))
	}
	defer func() {
		if err := resp.Close(); err != nil {
			g.Log().Error(ctx, err)
		}
	}()
	body := resp.ReadAll()
	g.Log().Debugf(ctx, "[SubscribeMap:%s:%s] Get %s %s", l.OrderId, l.ExpressNum, mapTrackUrlVar.String(), string(body))

	// 解析响应
	errMsg := &model.Kd100RespMsg{}
	if err := json.Unmarshal(body, &errMsg); err != nil {
		return nil, nil, gerror.New(fmt.Sprintf("Error unmarshalling response body:%s", err))
	}
	if errMsg.ReturnCode != "" {
		return nil, errMsg, nil
	}

	out := &model.Kd100MapTrackResp{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, nil, gerror.New(fmt.Sprintf("Error unmarshalling response body:%s", err))
	}
	return out, nil, nil
}

// injectMapTrackParam 地图轨迹查询参数构建
func (s *sLogisticsTrack) injectMapTrackParam(ctx context.Context, l *entity.OrderLogistics, param *model.Kd100MapTrackParam) error {

	express, errExpress := service.ExpressBase().Get(ctx, l.ExpressId)
	if errExpress != nil {
		return errExpress
	}
	if express == nil {
		return gerror.Newf("快递公司信息不存在")
	}

	deliveryAddress, errDeliveryAddress := service.OrderDeliveryAddress().Get(ctx, l.OrderId)
	if errDeliveryAddress != nil {
		return errDeliveryAddress
	}
	if deliveryAddress == nil {
		return gerror.Newf("收货地址信息不存在")
	}
	shippingAddress, errShippingAddress := dao.OrderLogisticsAddress.FindOne(ctx, &do.OrderLogisticsAddressListInput{
		Where: do.OrderLogisticsAddress{
			LogisticId: l.LogisticId,
		},
	})
	if errShippingAddress != nil {
		return errShippingAddress
	}
	if shippingAddress == nil {
		return gerror.Newf("发货地址信息不存在")
	}
	from := fmt.Sprintf("%s%s%s", shippingAddress.Province, shippingAddress.City, shippingAddress.County)
	to := fmt.Sprintf("%s%s%s", deliveryAddress.DaProvince, deliveryAddress.DaCity, deliveryAddress.DaCounty)

	param.Com = express.ExpressPinyin100
	param.Num = l.ExpressNum
	param.Phone = deliveryAddress.DaMobile
	param.From = from
	param.To = to
	return nil
}

// SubscribeMap 地图轨迹订阅
func (s *sLogisticsTrack) SubscribeMap(ctx context.Context, logisticId string) error {
	orderLogistics, errOrderLogistics := s.getOrderLogistics(ctx, logisticId)
	if errOrderLogistics != nil {
		return errOrderLogistics
	}

	param := model.Kd100MapSubscribeParam{
		Parameters: model.Kd100MapSubscribeCallBackParam{},
	}
	in := do.LogisticsMapSub{}
	if err := s.injectMapSubscribeParam(ctx, orderLogistics, &param, &in); err != nil {
		return err
	}
	_, errAdd := service.LogisticsMapSub().Add(ctx, &in)
	if errAdd != nil {
		return errAdd
	}

	msg, errRetry := s.retrySubscribeMap(ctx, param, 3)
	if errRetry != nil {
		return errRetry
	}
	in.ReturnCode = msg.ReturnCode
	in.Message = msg.Message
	_, errAdd = service.LogisticsMapSub().Edit(ctx, &in)
	if errAdd != nil {
		return errAdd
	}

	return nil
}

// retrySubscribeMap 地图轨迹订阅
func (s *sLogisticsTrack) retrySubscribeMap(ctx context.Context, param model.Kd100MapSubscribeParam, retry int) (*model.Kd100RespMsg, error) {
	var err error
	var msg *model.Kd100RespMsg
	for i := 0; i < retry; i++ {
		msg, err = s.doSubscribeMap(ctx, param)
		if err != nil {
			continue
		}
		if msg.ReturnCode == consts.Kd100ReturnCodeSubscribeSuccess ||
			msg.ReturnCode == consts.Kd100ReturnCodeSubscribeRepeat {
			break
		}
	}
	return msg, err
}

// doSubscribeMap 地图轨迹订阅
func (s *sLogisticsTrack) doSubscribeMap(ctx context.Context, param model.Kd100MapSubscribeParam) (*model.Kd100RespMsg, error) {
	mapTrackSubUrlVar := g.Cfg("logistics").MustGet(ctx, "kuaidi100.mapTrackSubUrl")

	// 将请求参数转换为URL编码
	data := url.Values{}
	data.Set("schema", "json")
	data.Set("param", gconv.String(param))
	encodedData := data.Encode()
	g.Log().Debugf(ctx, "[SubscribeMap:%s] Post %s %s", param.Number, mapTrackSubUrlVar, gconv.String(param))

	resp, err := g.Client().
		SetContentType("application/x-www-form-urlencoded").
		Post(context.Background(), mapTrackSubUrlVar.String(), encodedData)

	g.Log().Debugf(ctx, "[SubscribeMap:%s] Post %s %s", param.Number, mapTrackSubUrlVar, encodedData)
	if err != nil {
		g.Log().Debugf(ctx, "[SubscribeMap:%s] Post %s request err %s", param.Number, mapTrackSubUrlVar, err)
		return nil, gerror.New(fmt.Sprintf("Error creating request: %s", err))
	}
	defer func() {
		if err := resp.Close(); err != nil {
			g.Log().Error(ctx, err)
		}
	}()

	body := resp.ReadAll()
	g.Log().Debugf(ctx, "[SubscribeMap:%s] Post %s body %s", param.Number, mapTrackSubUrlVar, string(body))
	// 解析响应
	errMsg := &model.Kd100RespMsg{}
	if err := json.Unmarshal(body, &errMsg); err != nil {
		return nil, gerror.New(fmt.Sprintf("Error unmarshalling response body:%s", err))
	}
	return errMsg, nil
}

// injectMapSubscribeParam 地图轨迹查询参数构建
func (s *sLogisticsTrack) injectMapSubscribeParam(ctx context.Context, l *entity.OrderLogistics, param *model.Kd100MapSubscribeParam, in *do.LogisticsMapSub) error {
	keyVar, errCfg := g.Cfg("logistics").Get(ctx, "kuaidi100.key")
	if errCfg != nil {
		return errCfg
	}
	sellerDomain := global.SellerDomain
	mapTrackPollUrlVar, errCfg := g.Cfg("logistics").Get(ctx, "kuaidi100.mapTrackPollUrl")
	if errCfg != nil {
		return errCfg
	}
	r := g.RequestFromCtx(ctx)
	mapTrackPollUrl := fmt.Sprintf("%s://%s/%s", r.GetSchema(), sellerDomain, mapTrackPollUrlVar.String())

	express, errExpress := service.ExpressBase().Get(ctx, l.ExpressId)
	if errExpress != nil {
		return errExpress
	}
	if express == nil {
		return gerror.Newf("快递公司信息不存在")
	}

	deliveryAddress, errDeliveryAddress := service.OrderDeliveryAddress().Get(ctx, l.OrderId)
	if errDeliveryAddress != nil {
		return errDeliveryAddress
	}
	if deliveryAddress == nil {
		return gerror.Newf("收货地址信息不存在")
	}

	shippingAddress, errShippingAddress := dao.OrderLogisticsAddress.FindOne(ctx, &do.OrderLogisticsAddressListInput{
		Where: do.OrderLogisticsAddress{
			LogisticId: l.LogisticId,
		},
	})
	if errShippingAddress != nil {
		return errShippingAddress
	}
	if shippingAddress == nil {
		return gerror.Newf("发货地址信息不存在")
	}

	oldSub, errSub := dao.LogisticsMapSub.FindOne(ctx, &do.LogisticsMapSubListInput{
		Where: do.LogisticsMapSub{
			Number:  l.ExpressNum,
			Company: express.ExpressPinyin100,
		},
	})
	if errSub != nil {
		return errSub
	}
	from := fmt.Sprintf("%s%s%s", shippingAddress.Province, shippingAddress.City, shippingAddress.County)
	to := fmt.Sprintf("%s%s%s", deliveryAddress.DaProvince, deliveryAddress.DaCity, deliveryAddress.DaCounty)

	param.Company = express.ExpressPinyin100
	param.Number = l.ExpressNum
	param.Key = keyVar.String()
	param.From = from
	param.To = to
	param.Parameters.CallbackUrl = mapTrackPollUrl
	param.Parameters.Phone = deliveryAddress.DaMobile
	// 快递单号相同，salt相同
	if oldSub != nil {
		param.Parameters.Salt = oldSub.Salt
	} else {
		param.Parameters.Salt = gconv.String(rand.Int32())
	}
	param.Parameters.ResultV2 = "5"

	in.Number = l.ExpressNum
	in.LogisticId = l.LogisticId
	in.StoreId = l.StoreId
	in.Key = param.Key
	in.Company = param.Company
	in.From = param.From
	in.To = param.To
	in.Callbackurl = param.Parameters.CallbackUrl
	in.Salt = param.Parameters.Salt
	in.Phone = param.Parameters.Phone
	in.Mapconfigkey = param.Parameters.MapConfigKey
	in.Resultv2 = param.Parameters.ResultV2
	in.ReturnCode = ""

	return nil
}

// PollMap 地图轨迹推送
func (s *sLogisticsTrack) PollMap(ctx context.Context, in *model.Kd100MapPollReq) *model.Kd100RespMsg {
	g.Log().Debug(ctx, "PollMap", in)
	err500 := &model.Kd100RespMsg{Result: false, ReturnCode: "501", Message: "服务器错误"}
	err511 := &model.Kd100RespMsg{Result: false, ReturnCode: "511", Message: "参数检验失败"}
	if in == nil || in.Param.LastResult.Nu == "" {
		g.Log().Error(ctx, "PollMap Parameter verification failed: ", in)
		return err511
	}
	mapSubs, errMapSub := service.LogisticsMapSub().Find(ctx, &do.LogisticsMapSubListInput{
		Where: do.LogisticsMapSub{
			Number:  in.Param.LastResult.Nu,
			Company: in.Param.LastResult.Com,
		},
	})
	if errMapSub != nil || len(mapSubs) == 0 {
		g.Log().Errorf(ctx, "[PollMap:%s] find LogisticsMapSub err: %v,%+v", in.Param.LastResult.Nu, errMapSub, mapSubs)
		return err500
	}
	//mapSub := mapSubs[0]

	r := ghttp.RequestFromCtx(ctx)
	g.Log().Debugf(ctx, "[PollMap:%s] PostForm param: %s", in.Param.LastResult.Nu, r.PostForm.Get("param"))

	for _, mapSub := range mapSubs {
		signStr := fmt.Sprintf("%s%s", r.PostForm.Get("param"), mapSub.Salt)
		sign := s.Md5([]byte(signStr))
		if sign != in.Sign {
			g.Log().Errorf(ctx, "[PollMap:%s] sgin verification failed: %s, %s ,%s", in.Param.LastResult.Nu, sign, in.Sign, signStr)
			return err511
		} else {
			g.Log().Debugf(ctx, "[PollMap:%s] sgin verification success: %s, %s", in.Param.LastResult.Nu, sign, in.Sign)
		}

		data := do.LogisticsMapPoll{
			LogisticId:  mapSub.LogisticId,
			StoreId:     mapSub.StoreId,
			Xstatus:     in.Param.Status,
			Xbillstatus: in.Param.BillStatus,
			Xmessage:    in.Param.Message,
			Data:        "[]",
			RouteInfo:   "{}",
		}
		if err := gconv.Scan(in.Param, &data); err != nil {
			return err500
		}
		if err := gconv.Scan(in.Param.LastResult, &data); err != nil {
			return err500
		}

		if !g.IsEmpty(in.Param.LastResult.Data) {
			data.Data = gconv.String(in.Param.LastResult.Data)
		}
		if !g.IsEmpty(in.Param.LastResult.RouteInfo) {
			data.RouteInfo = gconv.String(in.Param.LastResult.RouteInfo)
		}
		data.Param = gconv.String(in)

		g.Log().Debugf(ctx, "[PollMap:%s] %s", in.Param.LastResult.Nu, data)
		errTx := dao.LogisticsMapPoll.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

			_, errAdd := service.LogisticsMapPoll().Add(ctx, &data)
			if errAdd != nil {
				g.Log().Debugf(ctx, "[PollMap:%s] LogisticsMapPoll add failed: %s, %v", in.Param.LastResult.Nu, data, errAdd)
				return errAdd
			}
			_, errOrderLogisticsEdit := dao.OrderLogistics.EditWhere(ctx,
				&do.OrderLogisticsListInput{Where: do.OrderLogistics{
					LogisticId: mapSub.LogisticId,
				}},
				&do.OrderLogistics{LogisticsState: data.State},
			)
			if errOrderLogisticsEdit != nil {
				g.Log().Debugf(ctx, "[PollMap:%s] OrderLogistics edit failed: %v", in.Param.LastResult.Nu, errOrderLogisticsEdit)
				return errOrderLogisticsEdit
			}
			return nil
		})
		if errTx != nil {
			return err500
		}

	}
	return &model.Kd100RespMsg{
		Result:     true,
		ReturnCode: "200",
		Message:    "成功",
	}
}

// Md5 生成md5
func (s *sLogisticsTrack) Md5(in []byte) string {
	md5Hash := md5.New()

	// 将字节切片写入md5Hash
	md5Hash.Write(in)

	// 获取md5Hash的摘要
	summary := md5Hash.Sum(nil)

	// 将摘要转换为十六进制字符串
	hexSummary := hex.EncodeToString(summary)

	return strings.ToUpper(hexSummary)
}
