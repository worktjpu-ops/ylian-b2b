package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserSearchHistoryDao is the data access object for table shop_user_search_history.
type UserSearchHistoryDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns UserSearchHistoryColumns // columns contains all the column names of Table for convenient usage.
}

// UserSearchHistoryColumns defines and stores column names for table shop_user_search_history.
type UserSearchHistoryColumns struct {
	SearchId        string // md5.userid.keyword
	SearchKeyword   string // 搜索关键词
	SearchCharIndex string // 拼音索引
	SearchNums      string // 搜索次数
	UserId          string // 搜索用户
	CreatedAt       string // 创建时间
	UpdatedAt       string // 跟新时间
	Version         string // 乐观锁
}

// userSearchHistoryColumns holds the columns for table shop_user_search_history.
var userSearchHistoryColumns = UserSearchHistoryColumns{
	SearchId:        "search_id",
	SearchKeyword:   "search_keyword",
	SearchCharIndex: "search_char_index",
	SearchNums:      "search_nums",
	UserId:          "user_id",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	Version:         "version",
}

// NewUserSearchHistoryDao creates and returns a new DAO object for table data access.
func NewUserSearchHistoryDao() *UserSearchHistoryDao {
	return &UserSearchHistoryDao{
		group:   "shop",
		table:   "shop_user_search_history",
		columns: userSearchHistoryColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserSearchHistoryDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *UserSearchHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserSearchHistoryDao) Columns() UserSearchHistoryColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserSearchHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserSearchHistoryDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserSearchHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
