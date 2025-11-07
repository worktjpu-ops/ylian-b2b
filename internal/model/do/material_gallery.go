package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// MaterialGallery is the golang structure of table sys_material_gallery for DAO operations like Where/Data.
type MaterialGallery struct {
	g.Meta           `orm:"table:sys_material_gallery, do:true"`
	GalleryId        interface{} // 分类编号
	GalleryName      interface{} // 分类名称
	GalleryDesc      interface{} // 分类描述
	GalleryNum       interface{} // 素材数量
	GalleryIsDefault interface{} // 是否默认(BOOL):0-否;1-是
	GallerySort      interface{} // 分类排序
	GalleryType      interface{} // 分类类型
	GalleryCover     interface{} // 分类封面
	StoreId          interface{} // 所属店铺
	SubsiteId        interface{} // 所属分站:0-总站
	Version          interface{} // 版本
}

type MaterialGalleryListInput struct {
	ml.BaseList
	Where MaterialGallery // 查询条件
}

type MaterialGalleryListOutput struct {
	Items   []*entity.MaterialGallery // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

type MaterialGalleryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
