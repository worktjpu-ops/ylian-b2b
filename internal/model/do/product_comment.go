package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductComment is the golang structure of table pt_product_comment for DAO operations like Where/Data.
type ProductComment struct {
	g.Meta             `orm:"table:pt_product_comment, do:true"`
	CommentId          interface{} // 评价编号
	OrderId            interface{} // 订单编号
	ProductId          interface{} // 产品编号
	ItemId             interface{} // 商品编号
	ItemName           interface{} // 商品规格
	StoreId            interface{} // 店铺编号
	StoreName          interface{} // 店铺名称
	BuyerStoreId       interface{} // 买家店铺编号
	BuyerStoreName     interface{} // 买家店铺名称
	CommentTags        interface{} // 评论标签
	UserId             interface{} // 买家编号
	UserName           interface{} // 买家姓名:user_nickname
	CommentPoints      interface{} // 获得积分:冗余，独立表记录
	CommentScores      interface{} // 评价星级:1-5积分
	CommentContent     interface{} // 评价内容
	CommentImage       interface{} // 评论上传的图片(DOT)
	CommentHelpful     interface{} // 有帮助
	CommentNohelpful   interface{} // 无帮助
	CommentTime        *gtime.Time // 评价时间
	CommentIsAnonymous interface{} // 匿名评价
	CommentEnable      interface{} // 评价信息的状态(BOOL): 1-正常显示; 0-禁止显示
	ChainId            interface{} // 门店编号
	SubsiteId          interface{} // 所属分站:0-总站
}
