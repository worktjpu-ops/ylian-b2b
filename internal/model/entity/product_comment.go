// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/lib/pq"
)

// ProductComment is the golang structure for table product_comment.
type ProductComment struct {
	CommentId          uint64        `json:"comment_id"           `                            // 评价编号
	OrderId            string        `json:"order_id"             `                            // 订单编号
	ProductId          uint64        `json:"product_id"           `                            // 产品编号
	ItemId             uint64        `json:"item_id"              `                            // 商品编号
	ItemName           string        `json:"item_name"            `                            // 商品规格
	StoreId            uint          `json:"store_id"             `                            // 店铺编号
	StoreName          string        `json:"store_name"           `                            // 店铺名称
	BuyerStoreId       int64         `json:"buyer_store_id"       orm:"buyer_store_id"       ` // 买家店铺编号
	BuyerStoreName     string        `json:"buyer_store_name"     orm:"buyer_store_name"     ` // 买家店铺名称
	CommentTags        pq.Int32Array `json:"comment_tags"        orm:"comment_tags"         `  // 评论标签
	UserId             uint          `json:"user_id"              `                            // 买家编号
	UserName           string        `json:"user_name"            `                            // 买家姓名:user_nickname
	CommentPoints      float64       `json:"comment_points"       `                            // 获得积分:冗余，独立表记录
	CommentScores      uint          `json:"comment_scores"       `                            // 评价星级:1-5积分
	CommentContent     string        `json:"comment_content"      `                            // 评价内容
	CommentImage       string        `json:"comment_image"        `                            // 评论上传的图片(DOT)
	CommentHelpful     uint          `json:"comment_helpful"      `                            // 有帮助
	CommentNohelpful   uint          `json:"comment_nohelpful"    `                            // 无帮助
	CommentTime        *gtime.Time   `json:"comment_time"         `                            // 评价时间
	CommentIsAnonymous uint          `json:"comment_is_anonymous" `                            // 匿名评价
	CommentEnable      bool          `json:"comment_enable"       `                            // 评价信息的状态(BOOL): 1-正常显示; 0-禁止显示
	ChainId            uint          `json:"chain_id"             `                            // 门店编号
	SubsiteId          uint          `json:"subsite_id"           `                            // 所属分站:0-总站

	// 表中不存在的字段
	UserAvatar     string      `json:"user_avatar" orm:"-"`       // 用户头像
	StoreLogo      string      `json:"store_logo"  orm:"-"`       // 店铺logo
	BuyerStoreLogo string      `json:"buyer_store_logo"  orm:"-"` // 店铺logo
	CommentReply   interface{} `json:"comment_reply" orm:"-"`     //当前使用活动编号
	helpful        uint        `json:"helpful" orm:"-"`           //
	ProductName    string      `json:"product_name" orm:"-"`      // 产品名称
}
