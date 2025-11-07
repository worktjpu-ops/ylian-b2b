package yeepay

import (
	"context"
	"encoding/json"
	"fmt"

	"yinglianai.com/utility/yeepay/consts"
)

// OpenAccountBook 开立记账簿
// 文档 https://open.yeepay.com/docs/apis/ptssfk/post__rest__v2.0__account__account-manage__account__open
func (c *Client) OpenAccountBook(ctx context.Context, bm map[string]any) (out *OpenAccountBookRes, err error) {
	_, bs, err := c.doPostJson(ctx, consts.OpenAccountBook, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*OpenAccountBookRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "AM00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// QueryAccountBook 查询记账簿
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__account__account-manage__account__query
func (c *Client) QueryAccountBook(ctx context.Context, bm map[string]any) (out *QueryAccountBookRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryAccountBook, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryAccountBookRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "AM00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// QueryAccountBalance 资金账户余额查询
// 文档 https://open.yeepay.com/docs/apis/fwssfk/options__rest__v1.0__account__balance__query
func (c *Client) QueryAccountBalance(ctx context.Context, merchantNo string) (out *QueryAccountBalanceRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryAccountBalance, map[string]any{"merchantNo": merchantNo})
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryAccountBalanceRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "UA00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// QueryAccountInfo 全部账户余额查询
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__account__accountinfos__query
func (c *Client) QueryAccountInfo(ctx context.Context, merchantNo string) (out *QueryAccountInfoRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryAccountInfo, map[string]any{"merchantNo": merchantNo})
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryAccountInfoRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "UA00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// RefundAccountBook 记账簿退款
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__account__account-book__refund
func (c *Client) RefundAccountBook(ctx context.Context, bm map[string]any) (out *RefundAccountBookRes, err error) {
	_, bs, err := c.doPost(ctx, consts.RefundAccountBook, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*RefundAccountBookRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "UA00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// AccountBookPayOrder 记账薄支付
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__account__enterprise__account-book-pay__order
func (c *Client) AccountBookPayOrder(ctx context.Context, bm map[string]any) (out *AccountBookPayOrderRes, err error) {
	_, bs, err := c.doPostJson(ctx, consts.AccountBookPayOrder, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*AccountBookPayOrderRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "UA00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Code)
	}
	return yopRsp.Result, nil
}

// AccountPayOrder 付款-下单
// 文档 https://open.yeepay.com/docs/apis/fwssfk/options__rest__v1.0__account__pay__order
func (c *Client) AccountPayOrder(ctx context.Context, bm map[string]any) (out *AccountPayOrderRes, err error) {
	_, bs, err := c.doPost(ctx, "/rest/v1.0/account/pay/order", bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*AccountPayOrderRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "UA00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}
