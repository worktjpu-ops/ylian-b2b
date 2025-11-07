package account

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/account"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerStore = cSellerStore{}
)

type cSellerStore struct{}

// Edit 创建店铺
func (c *cSellerStore) Edit(ctx context.Context, req *account.SellerMyStoreEditReq) (res *account.SellerMyStoreEditRes, err error) {
	err = dao.StoreBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		storeId := service.BizCtx().GetStoreId(ctx)
		store := &do.StoreBase{
			StoreName: req.StoreName,
			StoreLogo: req.StoreLogo,
		}
		_, errStoreBase := dao.StoreBase.Edit(ctx, storeId, store)
		if errStoreBase != nil {
			return errStoreBase
		}

		storeInfo := &do.StoreInfo{
			StoreId: storeId,
		}
		if errScan := gconv.Scan(req, &storeInfo); errScan != nil {
			return errScan
		}
		if _, errStoreInfo := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfo != nil {
			return errStoreInfo
		}

		return nil
	})

	res = &account.SellerMyStoreEditRes{}
	return res, nil
}

// MyStoreList 店铺列表
func (c *cSellerStore) MyStoreList(ctx context.Context, req *account.SellerMyStoreListReq) (res *account.SellerMyStoreListRes, err error) {
	input := model.StoreVoInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var result, errSrv = service.StoreBase().GetMyStoreList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.SellerMyStoreListRes)(result)

	return
}

// GetStoreDetail 店铺
func (c *cSellerStore) GetStoreDetail(ctx context.Context, req *account.SellerMyStoreReq) (res *account.SellerMyStoreRes, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.StoreBase().GetStoreDetail(ctx, storeId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*account.SellerMyStoreRes)(result)

	return res, nil
}
