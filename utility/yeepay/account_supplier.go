package yeepay

import (
	"context"
	"encoding/json"
	"fmt"
)

// ApplyAccountSupplier 付款到供应商--申请添加供应商
// 文档 https://open.yeepay.com/docs/apis/ptssfk/options__rest__v1.0__account__supplier__apply
func (c *Client) ApplyAccountSupplier(ctx context.Context, bm map[string]any) (out *ApplyAccountSupplierRes, err error) {
	_, bs, err := c.doPostJson(ctx, "/rest/v1.0/account/supplier/apply", bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*ApplyAccountSupplierRes]{}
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
