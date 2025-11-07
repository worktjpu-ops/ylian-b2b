package service

import (
	"context"
	"io"
	"net/http"

	"yinglianai.com/internal/model"
)

type (
	IMiniProgram interface {
		AppId(ctx context.Context) string
		MchAppKey(ctx context.Context, appId ...string) string
		Login(ctx context.Context, code string) (*model.WechatLoginOutput, error)
		GetPhoneNumber(ctx context.Context, code string) (*model.WechatGetNumberOutput, error)
		VerifyURL(ctx context.Context) error
		CallbackNotify(ctx context.Context, req *http.Request, w io.Writer) error
		CheckSession(ctx context.Context, openId string, sessionKey string) (bool, error)
		GenerateURLScheme(ctx context.Context, in *model.WechatGenerateURLSchemeInput) (string, error)
		AggPayTutelage(ctx context.Context, in *model.WechatB2bPayInput) (*model.WechatB2bPayOutput, error)
		GetOrder(ctx context.Context, orderId string) (out *model.WechatB2bGetOrderOutput, err error)
		Refund(ctx context.Context, in *model.WechatB2bRefundOrderInput) (out *model.WechatB2bRefundOrderOutput, err error)
		QueryRefund(ctx context.Context, in *model.WechatB2bQueryRefundOrderInput) (out *model.WechatB2bQueryRefundOrderOutput, err error)
		AddProfitSharingAccount(ctx context.Context, in *model.WechatB2bAddProfitSharingAccountInput) error

		CreateProfitSharingOrder(ctx context.Context, in *model.WechatB2bCreateProfitSharingOrderInput) error
		GetRetailInfo(ctx context.Context, openId, mobilePhone string) (model.WechatB2bRetailInfoOutput, error)
		FetchBill(ctx context.Context, billDate string) (*model.WechatB2bBillOutput, error)
		SendMessage(ctx context.Context, in *model.WechatSendMessageInput) error
	}
)

var (
	localMiniProgram IMiniProgram
)

func MiniProgram() IMiniProgram {
	if localMiniProgram == nil {
		panic("implement not found for interface IMiniProgram, forgot register?")
	}
	return localMiniProgram
}

func RegisterMiniProgram(i IMiniProgram) {
	localMiniProgram = i
}
