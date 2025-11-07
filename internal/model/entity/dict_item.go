package entity

// DictItem is the golang structure for table dict_item.
type DictItem struct {
	DictItemId      string `json:"dict_item_id"      ` // 字典项编号
	DictItemName    string `json:"dict_item_name"    ` // 字典项名称
	DictItemCode    string `json:"dict_item_code"    ` // 字典项值
	DictId          string `json:"dict_id"           ` // 字典类型
	DictItemStatus  bool   `json:"dict_item_status"  ` // 是否使用(BOOL):0-未用;1-使用
	DictItemNote    string `json:"dict_item_note"    ` // 备注
	DictItemSort    uint   `json:"dict_item_sort"    ` // 显示顺序
	DictItemEnable  bool   `json:"dict_item_enable"  ` // 是否启用(BOOL):0-禁用;1-启用
	DictItemBuildin bool   `json:"dict_item_buildin" ` // 系统内置(BOOL):1-是; 0-否
}
