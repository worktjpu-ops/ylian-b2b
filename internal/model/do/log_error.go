package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// LogError is the golang structure of table sys_log_error for DAO operations like Where/Data.
type LogError struct {
	g.Meta       `orm:"table:sys_log_error, do:true"`
	LogErrorId   interface{} // 日志编号
	LogErrorType interface{} // 日志类型
	LogErrorName interface{} // 日志名称
	LogErrorLine interface{} // 日志文件
	LogErrorTime interface{} // 日志时间
	LogErrorInfo interface{} // 日志内容
	LogErrorDate *gtime.Time // 日志日期
	LogTime      interface{} // 日志时间
}

type LogErrorListInput struct {
	ml.BaseList
	Where LogError // 查询条件
}

type LogErrorListOutput struct {
	Items   []*entity.LogError // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type LogErrorListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
