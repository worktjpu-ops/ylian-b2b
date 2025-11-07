// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserRoleCompanyDao is the data access object for table account_user_role_company.
type UserRoleCompanyDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns UserRoleCompanyColumns // columns contains all the column names of Table for convenient usage.
}

// UserRoleCompanyColumns defines and stores column names for table account_user_role_company.
type UserRoleCompanyColumns struct {
	Id           string //
	StoreId      string // 店铺编号
	UserId       string // 用户
	RoleId       string // 角色
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	StoreGroupId string // 集团组织架构
}

// userRoleCompanyColumns holds the columns for table account_user_role_company.
var userRoleCompanyColumns = UserRoleCompanyColumns{
	Id:           "id",
	StoreId:      "store_id",
	UserId:       "user_id",
	RoleId:       "role_id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	StoreGroupId: "store_group_id",
}

// NewUserRoleCompanyDao creates and returns a new DAO object for table data access.
func NewUserRoleCompanyDao() *UserRoleCompanyDao {
	return &UserRoleCompanyDao{
		group:   "account",
		table:   "account_user_role_company",
		columns: userRoleCompanyColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserRoleCompanyDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserRoleCompanyDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserRoleCompanyDao) Columns() UserRoleCompanyColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserRoleCompanyDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserRoleCompanyDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserRoleCompanyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
