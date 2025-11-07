package service

import (
	"context"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IDistrictBase interface {
		Tree(ctx context.Context, in *do.DistrictBaseListInput) (out []*model.DistrictTreeNode, err error)
		Find(ctx context.Context, in *do.DistrictBaseListInput) (out []*entity.DistrictBase, err error)
		List(ctx context.Context, in *do.DistrictBaseListInput) (out *do.DistrictBaseListOutput, err error)
		Add(ctx context.Context, in *do.DistrictBase) (out interface{}, err error)
		Edit(ctx context.Context, in *do.DistrictBase) (out interface{}, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
		// FindAddressFromText 查找地址
		FindAddressFromText(ctx context.Context, addressStr string) (*entity.OrderLogisticsAddress, error)
	}
)

var (
	localDistrictBase IDistrictBase
)

func DistrictBase() IDistrictBase {
	if localDistrictBase == nil {
		panic("implement not found for interface IDistrictBase, forgot register?")
	}
	return localDistrictBase
}

func RegisterDistrictBase(i IDistrictBase) {
	localDistrictBase = i
}
