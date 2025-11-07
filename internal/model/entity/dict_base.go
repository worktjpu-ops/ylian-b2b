package entity

// DictBase is the golang structure for table dict_base.
type DictBase struct {
	DictId      string `json:"dict_id"      ` // 主键编号
	DictName    string `json:"dict_name"    ` // 字典名称
	DictSort    uint   `json:"dict_sort"    ` // 显示顺序:从小到大
	DictNote    string `json:"dict_note"    ` // 字典备注
	DictEnable  bool   `json:"dict_enable"  ` // 是否启用(BOOL):0-禁用;1-启用
	DictBuildin bool   `json:"dict_buildin" ` // 系统内置(BOOL):1-是; 0-否
}
