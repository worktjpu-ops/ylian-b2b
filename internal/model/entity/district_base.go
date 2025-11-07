package entity

// DistrictBase is the golang structure for table district_base.
type DistrictBase struct {
	DistrictId       uint    `json:"district_id"        ` // 地区编号
	DistrictName     string  `json:"district_name"      ` // 地区名称
	DistrictParentId uint    `json:"district_parent_id" ` // 上级编号
	DistrictLevel    uint    `json:"district_level"     ` // 地区等级
	DistrictCitycode string  `json:"district_citycode"  ` // 区号
	DistrictZipcode  string  `json:"district_zipcode"   ` // 邮编
	DistrictLng      float64 `json:"district_lng"       ` // 经度
	DistrictLat      float64 `json:"district_lat"       ` // 维度
	DistrictSort     uint    `json:"district_sort"      ` // 地区排序
}
