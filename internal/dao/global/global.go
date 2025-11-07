package global

import (
	"yinglianai.com/internal/model"
)

var (
	StateIdRow            []uint //启用的订单状态
	StateIdAll            []uint //所有预设订单状态
	StateIdSelect         []*model.SelectVo
	ReturnStateSelectList []*model.SelectVo

	ReturnStateIdList           []uint //启用的订单状态
	ReturnStateIdAll            []uint //所有预设订单状态
	ReturnStateIdSelect         []*model.SelectVo
	ReturnReturnStateSelectList []*model.SelectVo

	PaymentChannelSelect []*model.SelectVo //开启的支付方式
	PaymentChannelMap    map[uint]string   //

	UserLevelMap     map[uint]string  //
	UserLevelRateMap map[uint]float64 //

	BuyerDomain  string // 买家域名
	SellerDomain string // 卖家域名
	AdminDomain  string // 管理域名
)
