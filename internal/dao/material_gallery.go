package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalMaterialGalleryDao is internal type for wrapping internal DAO implements.
type internalMaterialGalleryDao = *internal.MaterialGalleryDao

// materialGalleryDao is the data access object for table sys_material_gallery.
// You can define custom methods on it to extend its functionality as you wish.
type materialGalleryDao struct {
	internalMaterialGalleryDao
}

var (
	// MaterialGallery is globally public accessible object for table sys_material_gallery operations.
	MaterialGallery = materialGalleryDao{
		internal.NewMaterialGalleryDao(),
	}
)

// Fill with you ideas below.
