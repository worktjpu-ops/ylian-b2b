package service

import (
	"context"

	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IMaterialGallery interface {
		Find(ctx context.Context, in *do.MaterialGalleryListInput) (out []*entity.MaterialGallery, err error)
		List(ctx context.Context, in *do.MaterialGalleryListInput) (out *do.MaterialGalleryListOutput, err error)
		Add(ctx context.Context, in *do.MaterialGallery) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.MaterialGallery) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IMaterialBase interface {
		Find(ctx context.Context, in *do.MaterialBaseListInput) (out []*entity.MaterialBase, err error)
		List(ctx context.Context, in *do.MaterialBaseListInput) (out *do.MaterialBaseListOutput, err error)
		Add(ctx context.Context, in *do.MaterialBase) (lastInsertId int64, err error)
		Edit(ctx context.Context, in *do.MaterialBase) (affected int64, err error)
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
)

var (
	localMaterialBase    IMaterialBase
	localMaterialGallery IMaterialGallery
)

func MaterialBase() IMaterialBase {
	if localMaterialBase == nil {
		panic("implement not found for interface IMaterialBase, forgot register?")
	}
	return localMaterialBase
}

func RegisterMaterialBase(i IMaterialBase) {
	localMaterialBase = i
}

func MaterialGallery() IMaterialGallery {
	if localMaterialGallery == nil {
		panic("implement not found for interface IMaterialGallery, forgot register?")
	}
	return localMaterialGallery
}

func RegisterMaterialGallery(i IMaterialGallery) {
	localMaterialGallery = i
}
