package entity

// ProductValidPeriod is the golang structure for table product_valid_period.
type ProductValidPeriod struct {
	ProductId                   uint64 `json:"product_id"                     ` // 产品编号
	ProductValidPeriod          uint   `json:"product_valid_period"           ` // 有效期:1001-长期有效;1002-自定义有效期;1003-购买起有效时长年单位
	ProductValidityStart        uint64 `json:"product_validity_start"         ` // 开始时间
	ProductValidityEnd          uint64 `json:"product_validity_end"           ` // 失效时间
	ProductValidityDuration     uint   `json:"product_validity_duration"      ` // 有效时长单位为天
	ProductValidType            uint   `json:"product_valid_type"             ` // 服务类型(ENUM):1001-到店服务;1002-上门服务
	ProductServiceDateFlag      bool   `json:"product_service_date_flag"      ` // 填写预约日期(BOOL):0-否;1-是
	ProductServiceContactorFlag bool   `json:"product_service_contactor_flag" ` // 填写联系人(BOOL):0-否;1-是
	ProductValidRefundFlag      bool   `json:"product_valid_refund_flag"      ` // 支持过期退款(BOOL):0-否;1-是
}
