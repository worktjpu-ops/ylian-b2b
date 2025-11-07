package model

import (
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type WarehouseBaseListVo struct {
	Id           uint   `json:"id"            ` // 仓库编号
	Number       string `json:"number"        ` // 仓库编号
	Name         string `json:"name"          ` // 仓库名称
	TypeId       uint   `json:"type_id"       ` // 仓库类型编号
	Enable       uint   `json:"enable"        ` // 仓库是否启用(BOOL):0-禁用;1-启用
	IsDefault    uint   `json:"is_default"    ` // 仓库是否默认(BOOL):0-非默认;1-默认仓库
	ProvinceId   int64  `json:"province_id"   ` // 省份 id
	Province     string `json:"province"      ` // 省份名字
	CityId       int64  `json:"city_id"       ` // 城市 id
	City         string `json:"city"          ` // 城市名字
	CountyId     int64  `json:"county_id"     ` // 区县 id
	County       string `json:"county"        ` // 区县
	Address      string `json:"address"       ` // 仓库地址
	Contact      string `json:"contact"       ` // 仓库联系人
	Phone        string `json:"phone"         ` // 仓库联系方式
	DeliveryType uint   `json:"delivery_type" ` // 发货属性(ENUM):1-发货仓库; 0-备货仓库
	DeliveryIds  string `json:"delivery_ids"  ` // 备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号
	StoreId      uint   `json:"store_id"      ` // 所属店铺
}

type WarehouseBaseListInput struct {
	ml.BaseList
	Where   do.WarehouseBase // 查询条件
	Search  string           `json:"search"  `
	StoreId uint             `json:"store_id"` // 店铺编号
	Enable  int              `json:"enable"`
}

type WarehouseBaseListOutput = ml.Pagination[*WarehouseBaseListVo]

type WarehouseCreateInput = WarehouseBaseListVo

type WarehouseEditInput = WarehouseBaseListVo

type WarehouseEditEnableInput struct {
	StoreId uint `json:"store_id"      ` // 所属店铺
	Id      uint `json:"id"            ` // 仓库编号
	Enable  uint `json:"enable"        ` // 仓库是否启用(BOOL):0-禁用;1-启用
}

type WarehouseBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}

type WarehouseItemListInput struct {
	ml.BaseList
	Where do.WarehouseItem // 查询条件
}

type WarehouseItemListOutput = ml.Pagination[*entity.WarehouseItem]

type WarehouseEditStorageLocationInput struct {
	StoreId     uint `json:"-"`
	WarehouseId int
	ItemId      []uint
	ZoneCode    string
	RowNum      string
	ShelfNum    string
	ColumnNum   string
}
