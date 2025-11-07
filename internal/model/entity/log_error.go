package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// LogError is the golang structure for table log_error.
type LogError struct {
	LogErrorId   uint64      `json:"log_error_id"   ` // 日志编号
	LogErrorType string      `json:"log_error_type" ` // 日志类型
	LogErrorName string      `json:"log_error_name" ` // 日志名称
	LogErrorLine string      `json:"log_error_line" ` // 日志文件
	LogErrorTime uint64      `json:"log_error_time" ` // 日志时间
	LogErrorInfo string      `json:"log_error_info" ` // 日志内容
	LogErrorDate *gtime.Time `json:"log_error_date" ` // 日志日期
	LogTime      uint64      `json:"log_time"       ` // 日志时间
}
