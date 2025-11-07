package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// MaterialBase is the golang structure for table material_base.
type MaterialBase struct {
	MaterialId       uint64      `json:"material_id"        ` // 素材编号
	MaterialNumber   string      `json:"material_number"    ` // 附件md5
	GalleryId        uint64      `json:"gallery_id"         ` // 分类编号
	StoreId          uint        `json:"store_id"           ` // 店铺编号
	UserId           uint        `json:"user_id"            ` // 用户编号
	SubsiteId        uint        `json:"subsite_id"         ` // 所属分站:0-总站
	MaterialUrl      string      `json:"material_url"       ` // 文件URL
	MaterialSource   string      `json:"material_source"    ` // 素材来源
	MaterialSort     uint        `json:"material_sort"      ` // 素材排序
	MaterialPath     string      `json:"material_path"      ` // 素材path:本地存储
	MaterialType     string      `json:"material_type"      ` // 素材类型
	MaterialImageH   uint        `json:"material_image_h"   ` // 素材高度
	MaterialImageW   uint        `json:"material_image_w"   ` // 素材宽度
	MaterialSize     uint64      `json:"material_size"      ` // 素材大小
	MaterialMimeType string      `json:"material_mime_type" ` // 素材类型
	MaterialAlt      string      `json:"material_alt"       ` // 素材alt
	MaterialName     string      `json:"material_name"      ` // 素材标题
	MaterialDesc     string      `json:"material_desc"      ` // 素材描述
	MaterialDuration string      `json:"material_duration"  ` // 素材时长:（音频/视频）
	MaterialTime     *gtime.Time `json:"material_time"      ` // 素材日期
}
