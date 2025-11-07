package yeepay

import (
	"context"
	"encoding/json"
	"fmt"

	"yinglianai.com/utility/yeepay/consts"
)

// AggPayTutelagePrePay 聚合支付托管下单
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__aggpay__tutelage__pre-pay
func (c *Client) AggPayTutelagePrePay(ctx context.Context, bm map[string]any) (out *AggPayTutelagePrePayRes, err error) {
	_, bs, err := c.doPost(ctx, consts.AggPayTutelagePrePay, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*AggPayTutelagePrePayRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "00000" {
		return yopRsp.Result, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// AggPayPrePay 聚合支付统一下单
// 文档 https://open.yeepay.com/docs/apis/INDUSTRY_SOLUTION/GENERAL/ptssfk/juhezhifu/options__rest__v1.0__aggpay__pre-pay
func (c *Client) AggPayPrePay(ctx context.Context, bm map[string]any) (out *AggPayPrePayRes, err error) {
	_, bs, err := c.doPost(ctx, consts.AggPayPrePay, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*AggPayPrePayRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}

	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// CloseAggPayOrder 聚合关单
// 支持关闭待支付订单，以渠道（微信/支付宝）的关单结果为准；若关单成功则用户不能再支付
// 文档 https://open.yeepay.com/docs/apis/ptssfk/post__rest__v1.0__aggpay__close-order
func (c *Client) CloseAggPayOrder(ctx context.Context, bm map[string]any) (out *CloseAggPayOrderRes, err error) {
	_, bs, err := c.doPost(ctx, consts.CloseAggPayOrder, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*CloseAggPayOrderRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}

	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// QueryWechatConfig 查询微信支付配置
func (c *Client) QueryWechatConfig(ctx context.Context, bm map[string]any) (out *WechatConfigRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryWechatConfig, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*WechatConfigRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// AddWechatConfig 公众号配置接口
// 文档 https://open.yeepay.com/docs/apis/bzshsfk/options__rest__v1.0__aggpay__wechat-config__add
func (c *Client) AddWechatConfig(ctx context.Context, bm map[string]any) (out *WechatConfigRes, err error) {
	_, bs, err := c.doPost(ctx, consts.AddWechatConfig, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*WechatConfigRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}
