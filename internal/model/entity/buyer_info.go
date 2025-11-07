package entity

// BuyerInfo is the golang structure for table shop_store_info.
type BuyerInfo struct {
	StoreId                uint   `json:"store_id"              `               // 供应商编号
	StoreAddress           string `json:"store_address"            `            // 供应商地址
	CompanyContacter       string `json:"company_contacter"            `        // 供应商联系人
	CompanyPhone           string `json:"company_phone"            `            // 供应商联系电话
	CompanyBusinessLicense string `json:"company_business_license"            ` // 供应商营业执照
	CompanyCode            string `json:"company_code"            `             // 供应商推荐码
}
