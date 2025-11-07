package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IContractType interface {
		Find(ctx context.Context, in *do.ContractTypeListInput) (out []*entity.ContractType, err error)
		List(ctx context.Context, in *do.ContractTypeListInput) (out *do.ContractTypeListOutput, err error)
		Add(ctx context.Context, in *do.ContractType) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.ContractType) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localContractType IContractType
)

func ContractType() IContractType {
	if localContractType == nil {
		panic("implement not found for interface IContractType, forgot register?")
	}
	return localContractType
}

func RegisterContractType(i IContractType) {
	localContractType = i
}
