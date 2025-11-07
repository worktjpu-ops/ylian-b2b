package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IDict interface {
		Find(ctx context.Context, in *do.DictBaseListInput) (out []*entity.DictBase, err error)
		List(ctx context.Context, in *do.DictBaseListInput) (out *do.DictBaseListOutput, err error)
		Add(ctx context.Context, in *do.DictBase) (out interface{}, err error)
		Edit(ctx context.Context, in *do.DictBase) (out interface{}, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IDictItem interface {
		Find(ctx context.Context, in *do.DictItemListInput) (out []*entity.DictItem, err error)
		List(ctx context.Context, in *do.DictItemListInput) (out *do.DictItemListOutput, err error)
		Add(ctx context.Context, in *do.DictItem) (out interface{}, err error)
		Edit(ctx context.Context, in *do.DictItem) (out interface{}, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localDict     IDict
	localDictItem IDictItem
)

func Dict() IDict {
	if localDict == nil {
		panic("implement not found for interface IDict, forgot register?")
	}
	return localDict
}

func RegisterDict(i IDict) {
	localDict = i
}

func DictItem() IDictItem {
	if localDictItem == nil {
		panic("implement not found for interface IDictItem, forgot register?")
	}
	return localDictItem
}

func RegisterDictItem(i IDictItem) {
	localDictItem = i
}
