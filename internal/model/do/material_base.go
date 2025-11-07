package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// MaterialBase is the golang structure of table sys_material_base for DAO operations like Where/Data.
type MaterialBase struct {
	g.Meta           `orm:"table:sys_material_base, do:true"`
	MaterialId       interface{} // 素材编号
	MaterialNumber   interface{} // 附件md5
	GalleryId        interface{} // 分类编号
	StoreId          interface{} // 店铺编号
	UserId           interface{} // 用户编号
	SubsiteId        interface{} // 所属分站:0-总站
	MaterialUrl      interface{} // 文件URL
	MaterialSource   interface{} // 素材来源
	MaterialSort     interface{} // 素材排序
	MaterialPath     interface{} // 素材path:本地存储
	MaterialType     interface{} // 素材类型
	MaterialImageH   interface{} // 素材高度
	MaterialImageW   interface{} // 素材宽度
	MaterialSize     interface{} // 素材大小
	MaterialMimeType interface{} // 素材类型
	MaterialAlt      interface{} // 素材alt
	MaterialName     interface{} // 素材标题
	MaterialDesc     interface{} // 素材描述
	MaterialDuration interface{} // 素材时长:（音频/视频）
	MaterialTime     *gtime.Time // 素材日期
}

type MaterialBaseListInput struct {
	ml.BaseList
	Where MaterialBase // 查询条件
}

type MaterialBaseListOutput struct {
	Items   []*entity.MaterialBase // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type MaterialBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
