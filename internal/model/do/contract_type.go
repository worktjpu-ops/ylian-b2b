package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ContractType is the golang structure of table sys_contract_type for DAO operations like Where/Data.
type ContractType struct {
	g.Meta              `orm:"table:sys_contract_type, do:true"`
	ContractTypeId      interface{} // 保障编号
	ContractTypeName    interface{} // 保障名称
	ContractTypeDesc    interface{} // 保障简写
	ContractTypeText    interface{} // 保障描述
	ContractTypeDeposit interface{} // 保证金
	ContractTypeIcon    interface{} // 项目图标
	ContractTypeUrl     interface{} // 说明网址
	ContractTypeOrder   interface{} // 保障排序
	ContractTypeEnable  interface{} // 是否开启(BOOL):0-关闭;1-开启
	ContractTypeBuildin interface{} // 系统内置(BOOL): 0-非内置;1-系统内置
}

type ContractTypeListInput struct {
	ml.BaseList
	Where ContractType // 查询条件
}

type ContractTypeListOutput struct {
	Items   []*entity.ContractType // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type ContractTypeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
