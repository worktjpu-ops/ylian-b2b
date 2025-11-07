package material

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sMaterialGallery struct{}

func init() {
	service.RegisterMaterialGallery(NewGallery())
}

func NewGallery() *sMaterialGallery {
	return &sMaterialGallery{}
}

// Find 查询数据
func (s *sMaterialGallery) Find(ctx context.Context, in *do.MaterialGalleryListInput) (out []*entity.MaterialGallery, err error) {
	out, err = dao.MaterialGallery.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sMaterialGallery) List(ctx context.Context, in *do.MaterialGalleryListInput) (out *do.MaterialGalleryListOutput, err error) {
	out, err = dao.MaterialGallery.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sMaterialGallery) Add(ctx context.Context, in *do.MaterialGallery) (lastInsertId int64, err error) {
	lastInsertId, err = dao.MaterialGallery.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sMaterialGallery) Edit(ctx context.Context, in *do.MaterialGallery) (affected int64, err error) {
	affected, err = dao.MaterialGallery.Edit(ctx, in.GalleryId, in)

	if err != nil {
		return 0, err
	}

	return
}

// Remove 删除多条记录模式
func (s *sMaterialGallery) Remove(ctx context.Context, id any) (affected int64, err error) {
	count, err := dao.MaterialBase.Count(ctx, &do.MaterialBaseListInput{Where: do.MaterialBase{MaterialType: id}})

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 个素材，不可删除", count))
	}

	affected, err = dao.MaterialGallery.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}
