// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductCommentDao is the data access object for table pt_product_comment.
type ProductCommentDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns ProductCommentColumns // columns contains all the column names of Table for convenient usage.
}

// ProductCommentColumns defines and stores column names for table pt_product_comment.
type ProductCommentColumns struct {
	CommentId          string // 评价编号
	OrderId            string // 订单编号
	ProductId          string // 产品编号
	ItemId             string // 商品编号
	ItemName           string // 商品规格
	StoreId            string // 店铺编号
	StoreName          string // 店铺名称
	BuyerStoreId       string // 买家店铺编号
	BuyerStoreName     string // 买家店铺名称
	CommentTags        string // 评论标签
	UserId             string // 买家编号
	UserName           string // 买家姓名:user_nickname
	CommentPoints      string // 获得积分:冗余，独立表记录
	CommentScores      string // 评价星级:1-5积分
	CommentContent     string // 评价内容
	CommentImage       string // 评论上传的图片(DOT)
	CommentHelpful     string // 有帮助
	CommentNohelpful   string // 无帮助
	CommentTime        string // 评价时间
	CommentIsAnonymous string // 匿名评价
	CommentEnable      string // 评价信息的状态(BOOL): 1-正常显示; 0-禁止显示
	ChainId            string // 门店编号
	SubsiteId          string // 所属分站:0-总站
	PrimaryKey         string // 主键
}

// productCommentColumns holds the columns for table pt_product_comment.
var productCommentColumns = ProductCommentColumns{
	CommentId:          "comment_id",
	OrderId:            "order_id",
	ProductId:          "product_id",
	ItemId:             "item_id",
	ItemName:           "item_name",
	StoreId:            "store_id",
	StoreName:          "store_name",
	BuyerStoreId:       "buyer_store_id",
	BuyerStoreName:     "buyer_store_name",
	CommentTags:        "comment_tags",
	UserId:             "user_id",
	UserName:           "user_name",
	CommentPoints:      "comment_points",
	CommentScores:      "comment_scores",
	CommentContent:     "comment_content",
	CommentImage:       "comment_image",
	CommentHelpful:     "comment_helpful",
	CommentNohelpful:   "comment_nohelpful",
	CommentTime:        "comment_time",
	CommentIsAnonymous: "comment_is_anonymous",
	CommentEnable:      "comment_enable",
	ChainId:            "chain_id",
	SubsiteId:          "subsite_id",
	PrimaryKey:         "comment_id",
}

// NewProductCommentDao creates and returns a new DAO object for table data access.
func NewProductCommentDao() *ProductCommentDao {
	return &ProductCommentDao{
		group:   "pt",
		table:   "pt_product_comment",
		columns: productCommentColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductCommentDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductCommentDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductCommentDao) Columns() ProductCommentColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductCommentDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductCommentDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductCommentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
