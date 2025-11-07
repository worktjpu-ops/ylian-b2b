// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ConfigBaseDao is the data access object for table sys_config_base.
type ConfigBaseDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns ConfigBaseColumns // columns contains all the column names of Table for convenient usage.
}

// ConfigBaseColumns defines and stores column names for table sys_config_base.
type ConfigBaseColumns struct {
	ConfigKey      string // 配置编码
	ConfigTitle    string // 配置标题
	ConfigDatatype string // 配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择
	ConfigOptions  string // 配置项
	ConfigValue    string // 配置值
	ConfigTypeId   string // 所属分类
	ConfigNote     string // 配置注释
	ConfigSort     string // 配置排序:从小到大
	ConfigEnable   string // 是否启用(BOOL):0-禁用;1-启用
	ConfigBuildin  string // 系统内置(BOOL):1-是; 0-否
}

// configBaseColumns holds the columns for table sys_config_base.
var configBaseColumns = ConfigBaseColumns{
	ConfigKey:      "config_key",
	ConfigTitle:    "config_title",
	ConfigDatatype: "config_datatype",
	ConfigOptions:  "config_options",
	ConfigValue:    "config_value",
	ConfigTypeId:   "config_type_id",
	ConfigNote:     "config_note",
	ConfigSort:     "config_sort",
	ConfigEnable:   "config_enable",
	ConfigBuildin:  "config_buildin",
}

// NewConfigBaseDao creates and returns a new DAO object for table data access.
func NewConfigBaseDao() *ConfigBaseDao {
	return &ConfigBaseDao{
		group:   "sys",
		table:   "sys_config_base",
		columns: configBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConfigBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConfigBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConfigBaseDao) Columns() ConfigBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConfigBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConfigBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConfigBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
