package entity

// BuyerManage is the golang structure for table shop_store_base, shop_store_info.
type BuyerManage struct {
	StoreId                uint   `json:"store_id"              `               // 供应商编号
	StoreName              string `json:"store_name"            `               // 供应商名称
	StoreAddress           string `json:"store_address"            `            // 供应商地址
	CompanyContacter       string `json:"company_contacter"            `        // 供应商联系人
	CompanyPhone           string `json:"company_phone"            `            // 供应商联系电话
	CompanyBusinessLicense string `json:"company_business_license"            ` // 供应商营业执照
	CompanyCode            string `json:"company_code"            `             // 供应商推荐码

	StoreType       uint   `json:"store_type"               `  // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreLogo       string `json:"store_logo"               `  // 店铺logo
	StoreProvinceId int64  `json:"store_province_id"        `  // 省份
	StoreProvince   string `json:"store_province"           `  // 省份
	StoreCityId     int64  `json:"store_city_id"            `  // 市
	StoreCity       string `json:"store_city"               `  // 市
	StoreCountyId   int64  `json:"store_county_id"          `  // 县区
	StoreCounty     string `json:"store_county"             `  // 县区
	StoreStateId    string `json:"store_state_id"          `   //审核状态
	StoreIsOpen     bool   `json:"store_is_open"             ` //禁用、启用状态

	CompanyNature string `json:"company_nature"             ` // 公司性质：1010 厂商;1020 经销商;1030 代理商;1040 分销商;1050 个体户;1060 农业生产基地;1070 农业合作社;1080 农民经纪人;1090 其他
	CompanyType   string `json:"company_type"               ` // 供应商公司类型: 10 企业商户;20 小微商户

	CompanyExpInfo string `json:"company_exp_info"               ` // 额外信息

	//CompanyIntl      string `json:"company_intl"      v:"required#请输入法人姓名"` // 电话国家码

	//CompanyLegalPerson     string `json:"company_legal_person"     v:"required#请输入法人姓名"`     // 公司法人
	//CompanyIdcard          string `json:"company_idcard"           v:"required#请输入身份证"`      // 公司法人省份证
	CompanyDoorheadPhoto string `json:"company_doorhead_photo"   ` // 门头照
}
