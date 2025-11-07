package store

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sStoreShareCode struct{}

func init() {
	service.RegisterStoreShareCode(NewStoreShareCode())
}

func NewStoreShareCode() *sStoreShareCode {
	return &sStoreShareCode{}
}

// Get 查询一条记录
func (s *sStoreShareCode) Get(ctx context.Context, id any) (out *entity.StoreShareCode, err error) {
	var entities []*entity.StoreShareCode
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreShareCode) Gets(ctx context.Context, id any) (list []*entity.StoreShareCode, err error) {
	list, err = dao.StoreShareCode.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreShareCode) Find(ctx context.Context, in *do.StoreShareCodeListInput) (out []*entity.StoreShareCode, err error) {
	out, err = dao.StoreShareCode.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreShareCode) List(ctx context.Context, in *do.StoreShareCodeListInput) (out *do.StoreShareCodeListOutput, err error) {
	out, err = dao.StoreShareCode.List(ctx, in)

	return out, err
}

// GenCode 新增
func (s *sStoreShareCode) GenCode(ctx context.Context) string {
	uuid := strings.ToUpper(guid.S() + grand.Letters(12))
	return uuid
}

// Add 新增
func (s *sStoreShareCode) Add(ctx context.Context, in *do.StoreShareCode) (code string, err error) {
	v := g.Cfg("yinglian").MustGet(ctx, "shareCode.expireTime")
	if v.Int() != 0 {
		in.ExpiredAt = gtime.Now().Add(time.Duration(v.Int()) * time.Second)
	}
	_, err = dao.StoreShareCode.Add(ctx, in)
	if err != nil {
		return "", err
	}

	return code, err
}

// Remove 删除多条记录模式
func (s *sStoreShareCode) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreShareCode.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Access 访问
func (s *sStoreShareCode) addRecord(ctx context.Context, userId, storeId uint, code string) error {
	record := do.StoreShareRecord{
		Code:    code,
		StoreId: service.BizCtx().GetStoreId(ctx),
		BuyerId: userId,
	}
	if _, err := service.StoreShareRecord().Add(ctx, &record); err != nil {
		return err
	}
	return nil
}

// Access 访问
func (s *sStoreShareCode) Access(ctx context.Context, buyerId, buyerStoreId uint, codeStr string) (uint, error) {
	if g.IsEmpty(codeStr) {
		return 0, gerror.New("分享码为空")
	}
	// 查询兑换码
	shareCode, errShareCode := service.StoreShareCode().Find(ctx, &do.StoreShareCodeListInput{
		Where: do.StoreShareCode{Code: codeStr},
	})
	if errShareCode != nil {
		return 0, errShareCode
	}
	if shareCode == nil || len(shareCode) == 0 {
		return 0, gerror.New("分享码不存在")
	}
	share := shareCode[0]
	if share.ExpiredAt != nil && share.ExpiredAt.Before(gtime.Now()) {
		g.Log().Errorf(ctx, "分享码: %s 已过期", codeStr)
		return 0, gerror.NewCode(code.ShareCodeExpire)
	}

	if !g.IsEmpty(buyerId) && !g.IsEmpty(buyerStoreId) {
		if err := s.addRecord(ctx, buyerId, buyerStoreId, codeStr); err != nil {
			return 0, err
		}
		errBind := service.StoreCustomer().BatchBindStore(ctx, &model.BatchBindBuyerInput{
			StoreId:       shareCode[0].StoreId,
			BuyerStoreIds: []uint{buyerStoreId},
			BuyerId:       buyerId,
			SellerId:      uint(shareCode[0].SellerId),
			ShareCode:     shareCode[0].Code,
			Scene:         "access",
		})

		if errBind != nil {
			return 0, errBind
		}
	}

	return share.StoreId, nil
}

// BindAccess 访问，绑定分享码
func (s *sStoreShareCode) BindAccess(ctx context.Context, buyerId, buyerStoreId uint, scene string) error {
	errTx := s.DoBindAccess(ctx, buyerId, buyerStoreId, scene)
	if errTx != nil {
		g.Log().Errorf(ctx, "绑定登录失败:%+v", errTx)
		return gerror.NewCode(code.ShareCodeBindFail)
	}
	return nil
}

// DoBindAccess 访问，绑定分享码
func (s *sStoreShareCode) DoBindAccess(ctx context.Context, buyerId, buyerStoreId uint, scene string) error {
	if g.IsEmpty(buyerStoreId) {
		return nil
	}
	shareCode, err := s.GetStoreIdFromCtx(ctx)
	if err != nil {
		return err
	}
	if shareCode == nil {
		return nil
	}

	return dao.StoreCustomer.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := s.addRecord(ctx, buyerId, buyerStoreId, shareCode.Code); err != nil {
			return err
		}
		errBind := service.StoreCustomer().BatchBindStore(ctx, &model.BatchBindBuyerInput{
			StoreId:       shareCode.StoreId,
			BuyerStoreIds: []uint{buyerStoreId},
			BuyerId:       buyerId,
			SellerId:      uint(shareCode.SellerId),
			ShareCode:     shareCode.Code,
			Scene:         scene,
		})
		return errBind
	})
}

// GetStoreIdFromCtx 从上下文获取店铺ID
func (s *sStoreShareCode) GetStoreIdFromCtx(ctx context.Context) (*entity.StoreShareCode, error) {
	req := g.RequestFromCtx(ctx)
	codeStr := req.Header.Get(consts.HttpYShareCode)

	if g.IsEmpty(codeStr) {
		return nil, nil
	}
	g.Log().Debugf(ctx, "分享码: %s", codeStr)
	// 查询兑换码
	shareCode, errShareCode := service.StoreShareCode().Find(ctx, &do.StoreShareCodeListInput{
		Where: do.StoreShareCode{Code: codeStr},
	})
	if errShareCode != nil {
		return nil, errShareCode
	}
	if shareCode == nil || len(shareCode) == 0 {
		return nil, nil
	}
	share := shareCode[0]
	if share.ExpiredAt != nil && share.ExpiredAt.Before(gtime.Now()) {
		g.Log().Errorf(ctx, "分享码: %s 已过期", codeStr)
		return nil, gerror.NewCode(code.ShareCodeExpire)
	}

	return share, nil
}
