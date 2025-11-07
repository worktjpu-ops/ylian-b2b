package yeepay

import (
	"context"
	"encoding/json"
	"fmt"
)

type modifySettleRatioRes map[string]any

func (c *Client) ModifySettleRatio(ctx context.Context, bm map[string]any) (out *modifySettleRatioRes, err error) {
	_, bs, err := c.doPost(ctx, `/rest/v1.0/settle/settle-way/modify-ratio`, bm)
	if err != nil {
		return nil, err
	}
	yopRsp := &CommonRsp[*modifySettleRatioRes]{}
	if err = json.Unmarshal(bs, yopRsp); err != nil {
		return nil, fmt.Errorf("[%s]: %v, bytes: %s", "unmarshal error", err, string(bs))
	}
	if yopRsp.ApiError != nil {
		return nil, yopRsp.ApiError
	}
	//if yopRsp.Result.ReturnCode != "UA00000" {
	//	return nil, NewApiError(yopRsp.Result.ReturnCode, yopRsp.Result.ReturnMsg)
	//}

	return yopRsp.Result, nil
}
