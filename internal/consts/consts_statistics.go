package consts

import "yinglianai.com/internal/model"

// UserType 用户类型(ENUM): A-A类活跃用户; B-B类活跃用户; C-C类活跃用户; I-非活跃用户; W-未支付用户; N-新增用户;
const (
	AActiveUserType    model.UserTypeEnum = "A" // A-A类活跃用户（即 有支付用户）;
	BActiveUserType    model.UserTypeEnum = "B" // B-B类活跃用户（即 有下单/有交易但未支付用户 或 有收货/有发货 但 未下单/未交易&未支付用户）;
	CActiveUserType    model.UserTypeEnum = "C" // C-C类活跃用户（即 有下单/有交易但未支付用户 或 有加采/有商品 但 未收货/未发货&未下单/未交易&未支付用户）;
	InactiveUserType   model.UserTypeEnum = "I" // I-非活跃用户（即 没有加采/没有商品&未收货/未发货&未下单/未交易&未支付用户）;
	WithoutPayUserType model.UserTypeEnum = "W" // W-未支付用户;
	NewUserType        model.UserTypeEnum = "N" // N-新增用户（含新认证用户）;
)
