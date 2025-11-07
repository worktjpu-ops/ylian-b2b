// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderNoteDao is the data access object for table trade_order_note.
type OrderNoteDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns OrderNoteColumns // columns contains all the column names of Table for convenient usage.
}

// OrderNoteColumns defines and stores column names for table trade_order_note.
type OrderNoteColumns struct {
	Id          string // 发货地址编号
	ObjId       string // 对象编号
	StoreId     string // 店铺编号
	UserId      string // 用户编号
	UserAccount string // 用户账号
	Note        string // 备注留言
	NoteType    string // 类型： b_note:买家留言，s_note:卖家备注
	CreatedAt   string //
	UpdatedAt   string //
}

// orderNoteColumns holds the columns for table trade_order_note.
var orderNoteColumns = OrderNoteColumns{
	Id:          "id",
	ObjId:       "obj_id",
	StoreId:     "store_id",
	UserId:      "user_id",
	UserAccount: "user_account",
	Note:        "note",
	NoteType:    "note_type",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewOrderNoteDao creates and returns a new DAO object for table data access.
func NewOrderNoteDao() *OrderNoteDao {
	return &OrderNoteDao{
		group:   "trade",
		table:   "trade_order_note",
		columns: orderNoteColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderNoteDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderNoteDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderNoteDao) Columns() OrderNoteColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderNoteDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderNoteDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderNoteDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
