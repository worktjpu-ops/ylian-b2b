package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type SellerIndexStoreBankReq struct {
	g.Meta `path:"/pay/banks" tags:"账户列表" method:"get" summary:"店铺账户" auth:"res:SelleBank:r"`
	ml.BaseList
	IsEnable      *bool `json:"is_enable"`
	AccountTypeId []int `json:"account_type_id"`
}

type SellerIndexStoreBankRes model.StoreBankListOutput

type SellerStoreStoreBankReq struct {
	g.Meta         `path:"/pay/banks" tags:"账户列表" method:"post" summary:"创建店铺账户" auth:"res:SelleBank:c"`
	CardNo         string  `json:"card_no" v:"required|length:1,10#编码不能为空"`
	CardName       string  `json:"card_name" v:"required|length:1,20#账户名称不能为空"`
	BankName       string  `json:"bank_name"  v:"required|length:3,50#开户银行不能为空|银行名字长度应该为 3 - 50"`
	CardCode       string  `json:"card_code"  v:"required|length:13,19#银行账户不能为空|银行卡账户长度应该为 10 - 19"`
	InitialBalance float64 `json:"initial_balance" v:"min:0#银行账户不能为空"`
}

type SellerStoreStoreBankRes model.StoreBankCreateOutput

type SellerShowStoreBankReq struct {
	g.Meta `path:"/pay/banks/{bank_id}" tags:"账户列表" method:"get" summary:"获取店铺账户详情" auth:"res:SelleBank:r"`
	BankId int64 `json:"bank_id" v:"required#银行账户ID不能为空" dc:"银行账户ID"`
}

type SellerShowStoreBankRes struct {
}

type SellerUpdateStateStoreBankReq struct {
	g.Meta `path:"/pay/banks/{bank_id}/{state}" tags:"账户列表" method:"put" summary:"更新账户状态" auth:"res:SelleBank:r"`
	BankId int64  `json:"bank_id" v:"required#银行账户ID不能为空" dc:"银行账户ID"`
	State  string `json:"state" v:"required|in:enable,disable#状态不能为空" dc:"银行账户ID"`
}

type SellerUpdateStateStoreBankRes struct{}

type SellerDestroyStoreBankReq struct {
	g.Meta `path:"/pay/banks/{bank_id}" tags:"账户列表" method:"delete" summary:"删除店铺账户" auth:"res:SelleBank:r"`
	BankId int64 `json:"bank_id" v:"required#银行账户ID不能为空" dc:"银行账户ID"`
}

type SellerDestroyStoreBankRes struct{}
