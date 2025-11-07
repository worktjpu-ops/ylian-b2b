package yeepay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"yinglianai.com/utility/yeepay/consts"
)

// RegisterMerchant 特约商户入网(企业/个体)
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.0__mer__register__contribute__merchant
func (c *Client) RegisterMerchant(ctx context.Context, bm map[string]any) (out *RegisterMerchant, err error) {
	_, bs, err := c.doPost(ctx, consts.RegisterMerchant, bm)
	if err != nil {
		return nil, err
	}
	out = &RegisterMerchant{}
	yopRsp := &CommonRsp[*RegisterMerchant]{Result: out}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "NIG00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return out, nil
}

// RegisterMicroMerchant 特约商户入网(小微)
// https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.0__mer__register__contribute__micro
func (c *Client) RegisterMicroMerchant(ctx context.Context, bm map[string]any) (out *RegisterMicroMerchant, err error) {
	_, bs, err := c.doPost(ctx, consts.RegisterMicroMerchant, bm)
	if err != nil {
		return nil, err
	}
	out = &RegisterMicroMerchant{}
	yopRsp := &CommonRsp[*RegisterMicroMerchant]{Result: out}
	if err = json.Unmarshal(bs, &yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "NIG00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return out, nil
}

// QueryRegisterMerchant 商户入网进度查询接口
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.0__mer__register__query
func (c *Client) QueryRegisterMerchant(ctx context.Context, bm map[string]any) (out *QueryRegisterMerchantRes, err error) {
	_, bs, err := c.doGet(ctx, consts.QueryRegisterMerchant, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*QueryRegisterMerchantRes]{}
	if err = json.Unmarshal(bs, &yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "NIG00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// MerchantUploadFile 子商户入网资质文件上传
// 银行卡图片、身份证正反面不能超过5M
// 营业执照图片 不能超过4M
// 格式为 JPG（JPEG），BMP，PNG，GIF，TIFF，PDF
// 文档 https://open.yeepay.com/docs/apis/ptssfk/ruwang/options__yos__v1.0__sys__merchant__qual__upload
func (c *Client) MerchantUploadFile(ctx context.Context, fileName string, fileContent io.Reader) (out *MerchantUploadFile, err error) {
	_, bs, err := c.doPostFile(ctx, consts.MerchantUploadFile, "merQual", fileName, fileContent)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*MerchantUploadFile]{Result: out}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "REG00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}

// RepeatMerchantNotify 重复获取(短验/邮件/电子签章)
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v2.0__mer__notify__repeat
func (c *Client) RepeatMerchantNotify(ctx context.Context, bm map[string]any) (out *RepeatMerchantNotifyRes, err error) {
	_, bs, err := c.doPost(ctx, consts.RepeatMerchantNotify, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*RepeatMerchantNotifyRes]{Result: out}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	if yopRsp.Result.ReturnCode != "REG00000" {
		return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	}
	return yopRsp.Result, nil
}
