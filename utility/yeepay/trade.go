package yeepay

import (
	"context"
	"encoding/json"
	"fmt"

	"yinglianai.com/utility/yeepay/consts"
)

// QueryOrder 查询订单
// 文档 https://open.yeepay.com/docs/apis/ptssfk/get__rest__v1.0__trade__order__query
func (c *Client) QueryOrder(ctx context.Context, bm map[string]any) (out *QueryTradeOrderRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryOrder, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryTradeOrderRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// TradeRefund 订单处理器--退款请求
// 文档 https://open.yeepay.com/docs/apis/ptssfk/post__rest__v1.0__trade__refund
func (c *Client) TradeRefund(ctx context.Context, bm map[string]any) (out *TradeRefundRes, err error) {
	_, bs, err := c.doPost(ctx, consts.TradeRefund, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*TradeRefundRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// QueryTradeRefund 查询退款
// 文档 https://open.yeepay.com/docs/apis/ptssfk/get__rest__v1.0__trade__refund__query
func (c *Client) QueryTradeRefund(ctx context.Context, bm map[string]any) (out *TradeRefundRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryTradeRefund, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*TradeRefundRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// ApplyTradeDivide 申请分账
// 文档 https://open.yeepay.com/docs/apis/ptssfk/jiaoyi/options__rest__v1.0__divide__apply
func (c *Client) ApplyTradeDivide(ctx context.Context, bm map[string]any) (out *ApplyTradeDivideRes, err error) {
	_, bs, err := c.doPost(ctx, consts.ApplyDivide, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*ApplyTradeDivideRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// QueryTradeDivide 查询分账结果
// 文档 https://open.yeepay.com/docs/apis/ptssfk/get__rest__v1.0__divide__query
func (c *Client) QueryTradeDivide(ctx context.Context, bm map[string]any) (out *QueryTradeDivideRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryDivide, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryTradeDivideRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// CompleteTradeDivide 完结分账
// 文档 https://open.yeepay.com/docs/apis/ptssfk/jiaoyi/options__rest__v1.0__divide__complete
func (c *Client) CompleteTradeDivide(ctx context.Context, bm map[string]any) (out *CompleteTradeDivideRes, err error) {
	_, bs, err := c.doPost(ctx, consts.CompleteDivide, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*CompleteTradeDivideRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// ApplyTradeDivideRefund 申请分账资金归还
// 文档 https://open.yeepay.com/docs/apis/ptssfk/jiaoyi/options__rest__v1.0__divide__back
func (c *Client) ApplyTradeDivideRefund(ctx context.Context, bm map[string]any) (out *ApplyTradeDivideRefundRes, err error) {
	_, bs, err := c.doPost(ctx, consts.BackDivide, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*ApplyTradeDivideRefundRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// QueryTradeDivideRefund 查询分账资金归还结果
// 文档 https://open.yeepay.com/docs/apis/ptssfk/jiaoyi/options__rest__v1.0__divide__back
func (c *Client) QueryTradeDivideRefund(ctx context.Context, bm map[string]any) (out *ApplyTradeDivideRefundRes, err error) {
	_, bs, err := c.doPost(ctx, consts.BackDivide, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*ApplyTradeDivideRefundRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "OPR00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}
