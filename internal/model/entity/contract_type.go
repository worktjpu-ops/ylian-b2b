package entity

// ContractType is the golang structure for table contract_type.
type ContractType struct {
	ContractTypeId      uint    `json:"contract_type_id"      ` // 保障编号
	ContractTypeName    string  `json:"contract_type_name"    ` // 保障名称
	ContractTypeDesc    string  `json:"contract_type_desc"    ` // 保障简写
	ContractTypeText    string  `json:"contract_type_text"    ` // 保障描述
	ContractTypeDeposit float64 `json:"contract_type_deposit" ` // 保证金
	ContractTypeIcon    string  `json:"contract_type_icon"    ` // 项目图标
	ContractTypeUrl     string  `json:"contract_type_url"     ` // 说明网址
	ContractTypeOrder   uint    `json:"contract_type_order"   ` // 保障排序
	ContractTypeEnable  bool    `json:"contract_type_enable"  ` // 是否开启(BOOL):0-关闭;1-开启
	ContractTypeBuildin bool    `json:"contract_type_buildin" ` // 系统内置(BOOL): 0-非内置;1-系统内置
}
