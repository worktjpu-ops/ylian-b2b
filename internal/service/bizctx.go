package service

import (
	"context"

	"yinglianai.com/internal/model"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IBizCtx interface {
		Init(r *ghttp.Request, customCtx *model.Context)
		Get(ctx context.Context) *model.Context
		SetUser(ctx context.Context, ctxUser *model.ContextUser)
		// SwitchStore 切换店铺
		SwitchStore(ctx context.Context)
		GetUser(ctx context.Context) *model.ContextUser
		GetUserId(ctx context.Context) uint
		GetStoreId(ctx context.Context) uint
		GetStoreGroupId(ctx context.Context) int64
		GetStoreTpe(ctx context.Context) model.StoreTypeEnum
		GetPermissions(ctx context.Context) []string
		HasAllResource(ctx context.Context) bool
	}
)

var (
	localBizCtx IBizCtx
)

func BizCtx() IBizCtx {
	if localBizCtx == nil {
		panic("implement not found for interface IBizCtx, forgot register?")
	}
	return localBizCtx
}

func RegisterBizCtx(i IBizCtx) {
	localBizCtx = i
}
