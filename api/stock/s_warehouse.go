package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 仓库管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerWarehouseListReq struct {
	g.Meta `path:"/stock/warehouse/list" tags:"仓库管理" method:"get" summary:"仓库管理列表接口" auth:"res:SellerWarehouse:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `

	Search string `json:"search"      v:"y_search"` // 搜索
	Enable int    `json:"enable"      d:"1"`
}

type SellerWarehouseListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 仓库管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type WarehouseBaseListVo struct {
	Number       string `json:"number"        `                       // 仓库编号
	Name         string `json:"name"          v:"required#请输入仓库名称"`   // 仓库名称
	TypeId       uint   `json:"type_id"       `                       // 仓库类型编号
	Enable       uint   `json:"enable"        v:"required#请选择仓库是否启用"` // 仓库是否启用(BOOL):0-禁用;1-启用
	IsDefault    uint   `json:"is_default"    v:"required#请选择仓库是否默认"` // 仓库是否默认(BOOL):0-非默认;1-默认仓库
	ProvinceId   int64  `json:"province_id"      `                    // 省份 id
	Province     string `json:"province"            `                 // 省份名字
	CityId       int64  `json:"city_id"              `                // 城市 id
	City         string `json:"city"                    `             // 城市名字
	CountyId     int64  `json:"county_id"          `                  // 区县 id
	County       string `json:"county"                `               // 区县
	Address      string `json:"address"       `                       // 仓库地址
	Contact      string `json:"contact"`                              // 仓库联系人
	Phone        string `json:"phone"         v:"phone#请输入正确手机号码"`    // 仓库联系方式
	DeliveryType uint   `json:"delivery_type" `                       // 发货属性(ENUM):1-发货仓库; 0-备货仓库
	DeliveryIds  string `json:"delivery_ids"  `                       // 备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号
}

type SellerWarehouseAddReq struct {
	g.Meta `path:"/stock/warehouse/add" tags:"仓库管理" method:"post" summary:"仓库管理新增接口" auth:"res:SellerWarehouse:c"`
	WarehouseBaseListVo
}

type SellerWarehouseAddRes struct {
	WarehouseId int64 `json:"warehouse_id,omitempty"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑供应商信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerWarehouseEditReq struct {
	g.Meta `path:"/stock/warehouse/edit" tags:"仓库管理" method:"post" summary:"仓库管理修改接口" auth:"res:SellerWarehouse:u"`
	WarehouseBaseListVo
	Id uint `json:"id" v:"required#请输入仓库编号"`
}

type SellerWarehouseEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 查询供应商信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerWarehouseGetOneReq struct {
	g.Meta `path:"/stock/warehouse/one" tags:"仓库管理" method:"get" summary:"仓库管理详情接口" auth:"res:SellerWarehouse:r"`
	Id     uint `json:"id" v:"required#请输入仓库编号"`
}

type SellerWarehouseGetOneRes model.WarehouseBaseListVo

// ---------------------------------------------------------------------------------------------------------------------
// 供应商管理：状态
// ---------------------------------------------------------------------------------------------------------------------

type SellerWarehouseEditEnableReq struct {
	g.Meta `path:"/stock/warehouse/edit/enable" tags:"仓库管理" method:"post" summary:"仓库管理修改状态接口" auth:"res:SellerWarehouse:u"`

	Id     uint `json:"id" v:"required#请输入仓库编号"`
	Enable uint `json:"enable"        ` // 仓库是否启用(BOOL):0-禁用;1-启用
}

type SellerWarehouseEditEnableRes struct{}
