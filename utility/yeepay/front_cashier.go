package yeepay

import (
	"context"
	"encoding/json"
	"fmt"

	"yinglianai.com/utility/yeepay/consts"
)

// QueryBankTransfer 银行转账查询
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__frontcashier__bank-transfer__query
func (c *Client) QueryBankTransfer(ctx context.Context, bm map[string]any) (out *QueryBankTransferRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryBankTransfer, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryBankTransferRes]{}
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

// BankTransferPay 银行转账支付
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__frontcashier__bank-transfer__pay
func (c *Client) BankTransferPay(ctx context.Context, bm map[string]any) (out *BankTransferPayRes, err error) {
	_, bs, err := c.doPost(ctx, consts.BankTransferPay, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*BankTransferPayRes]{}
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

// RequestBindCard 中台绑卡-绑卡请求
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.1__frontcashier__bindcard__request
func (c *Client) RequestBindCard(ctx context.Context, bm map[string]any) (out *RequestBindCardRes, err error) {
	_, bs, err := c.doPost(ctx, consts.RequestBindCard, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*RequestBindCardRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	// 返回 NOP00000 代表短验发送成功，需调用短验确认接口
	// 返回 NOP04004 代表短验发送失败，需调用短验重发接口
	if yopRsp.Result.Code != "00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// ResendSMSBindCard 中台绑卡-短验重发
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.0__frontcashier__bindcard__resendsms
func (c *Client) ResendSMSBindCard(ctx context.Context, bm map[string]any) (out *ResendSMSBindCardRes, err error) {
	_, bs, err := c.doPost(ctx, consts.ResendSMSBindCard, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*ResendSMSBindCardRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	// 返回 NOP00000 代表短验发送成功
	if yopRsp.Result.Code != "00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// ConfirmBindCard 中台绑卡-短验确认
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.0__frontcashier__bindcard__confirm
func (c *Client) ConfirmBindCard(ctx context.Context, bm map[string]any) (out *ConfirmBindCardRes, err error) {
	_, bs, err := c.doPost(ctx, consts.ConfirmBindCard, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*ConfirmBindCardRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	// 返回 NOP00000 代表短验发送成功
	if yopRsp.Result.Code != "NOP00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}

// GetCardBinInfo 银行卡bin识别
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__frontcashier__getcardbin
func (c *Client) GetCardBinInfo(ctx context.Context, bm map[string]any) (out *CardBinInfoRes, err error) {
	_, bs, err := c.doPost(ctx, consts.GetCardBinInfo, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*CardBinInfoRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.Code != "NOP00000" {
		return nil, NewApiError(yopRsp.Result.Code, yopRsp.Result.Message)
	}
	return yopRsp.Result, nil
}
