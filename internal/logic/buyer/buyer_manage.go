package buyer

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sBuyerManage struct{}

func init() {
	service.RegisterBuyerManage(New())
}

func New() *sBuyerManage {
	return &sBuyerManage{}
}

// List 分页读取
func (s *sBuyerManage) List(ctx context.Context, in *do.BuyerManageListInput) (out *do.BuyerManageListOutput, err error) {
	//
	//
	input := model.StoreManageListInput{}
	if err := gconv.Scan(in, &input); err != nil {
		return nil, err
	}
	result, errSrv := service.StoreBase().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &out); err != nil {
		return nil, err
	}

	return
}

func (s *sBuyerManage) Statistics(ctx context.Context, in *model.StoreStatisticsInput) (out *model.StoreStatisticsOutput, err error) {

	out, err = service.StoreBase().GetStatistics(ctx, in)

	return out, err
}

// Add 新增
//func (s *sBuyerManage) Add(ctx context.Context, in *do.BuyerManage) (out int64, err error) {
// 不允许HTML代码
//if err = ghtml.SpecialCharsMapOrStruct(in); err != nil {
//	return out, err
//}

//	lastInsertId, err := dao.BuyerManage.AddBaseAndInfo(ctx, "", in)

//	if err != nil {
//		return out, err
//	}
//	return lastInsertId, err
//}

// Edit 编辑
//func (s *sBuyerManage) Edit(ctx context.Context, in *do.BuyerManage) (affected int64, err error) {
// 不允许HTML代码
//if err = ghtml.SpecialCharsMapOrStruct(in); err != nil {
//	return out, err
//}

//	affected, err = dao.BuyerManage.EditBaseAndInfo(ctx, in.StoreId, in)

//	return affected, err
//}
