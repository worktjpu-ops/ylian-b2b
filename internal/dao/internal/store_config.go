// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreConfigDao is the data access object for table shop_store_config.
type StoreConfigDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns StoreConfigColumns // columns contains all the column names of Table for convenient usage.
}

// StoreConfigColumns defines and stores column names for table shop_store_config.
type StoreConfigColumns struct {
	Key             string // 配置编码
	MyStoreId       string // 配置者store_id; 配置者为颖链时store_id为0
	CustomerStoreId string // 被配置者store_id
	Title           string // 配置标题
	Datatype        string // 配置类型(ENUM):readonly-只读文本;number-数字;text-单行文本;textarea-多行文本;array-数组;password-密码;radio-单选框;checkbox-复选框;select-下拉框;icon-字体图标;date-日期;datetime-时间;image-单张图片;images-多张图片;file-单个文件;files-多个文件;ueditor-富文本编辑器;area-地区选择
	Options         string // 配置项
	Value           string // 配置值
	DefaultValue    string // 默认配置值
	Type            string // 所属分类:s2b-供应商对采购商的配置; b2s-采购商对供应商的配置; y2s-颖链对供应商的配置; y2b-颖链对采购商的配置
	Note            string // 配置注释
	Sort            string // 配置排序:从小到大
	Enable          string // 是否启用(BOOL):0-禁用;1-启用
	CreatedAt       string //
	UpdatedAt       string //
}

// storeConfigColumns holds the columns for table shop_store_config.
var storeConfigColumns = StoreConfigColumns{
	Key:             "key",
	MyStoreId:       "my_store_id",
	CustomerStoreId: "customer_store_id",
	Title:           "title",
	Datatype:        "datatype",
	Options:         "options",
	Value:           "value",
	DefaultValue:    "default_value",
	Type:            "type",
	Note:            "note",
	Sort:            "sort",
	Enable:          "enable",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewStoreConfigDao creates and returns a new DAO object for table data access.
func NewStoreConfigDao() *StoreConfigDao {
	return &StoreConfigDao{
		group:   "shop",
		table:   "shop_store_config",
		columns: storeConfigColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreConfigDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreConfigDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreConfigDao) Columns() StoreConfigColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreConfigDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreConfigDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreConfigDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
