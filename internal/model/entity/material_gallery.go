package entity

// MaterialGallery is the golang structure for table material_gallery.
type MaterialGallery struct {
	GalleryId        uint64 `json:"gallery_id"         ` // 分类编号
	GalleryName      string `json:"gallery_name"       ` // 分类名称
	GalleryDesc      string `json:"gallery_desc"       ` // 分类描述
	GalleryNum       uint   `json:"gallery_num"        ` // 素材数量
	GalleryIsDefault uint   `json:"gallery_is_default" ` // 是否默认(BOOL):0-否;1-是
	GallerySort      uint   `json:"gallery_sort"       ` // 分类排序
	GalleryType      string `json:"gallery_type"       ` // 分类类型
	GalleryCover     string `json:"gallery_cover"      ` // 分类封面
	StoreId          uint   `json:"store_id"           ` // 所属店铺
	SubsiteId        uint   `json:"subsite_id"         ` // 所属分站:0-总站
	Version          uint   `json:"version"            ` // 版本
}
