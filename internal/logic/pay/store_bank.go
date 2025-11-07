package pay

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sStoreBank struct{}

func init() {
	service.RegisterStoreBank(NewStoreBank())
}

func NewStoreBank() *sStoreBank {
	return &sStoreBank{}
}

func (s *sStoreBank) List(ctx context.Context, in *model.StoreBankListInput) (out *model.StoreBankListOutput, err error) {
	in.Where.StoreId = in.StoreId
	in.Where.IsUnbind = false // 一定是未解绑的
	return dao.StoreBankCard.List(ctx, &in.BaseList, in.Where)
}

func (s *sStoreBank) Create(ctx context.Context, in *model.StoreBankCreateInput) (out *model.StoreBankCreateOutput, err error) {
	data := &do.StoreBankCard{}
	err = gconv.Scan(in, &data)
	if err != nil {
		return nil, err
	}
	data.Enable = true
	data.IsUnbind = false
	data.BingTime = gtime.Now()
	data.TypeId = "offline"

	lastId, err := dao.StoreBankCard.Add(ctx, data)
	return &model.StoreBankCreateOutput{BankId: lastId}, err
}

func (s *sStoreBank) EditState(ctx context.Context, in *model.StoreBankEditInput) (err error) {
	affected, err := dao.StoreBankCard.EditWhere(ctx, nil,
		&do.StoreBankCard{Enable: in.Enable},
		&do.StoreBankCard{BankId: in.BankId, StoreId: in.StoreId, Enable: !in.Enable})
	if err != nil {
		return err
	}
	if affected == 0 {
		return gerror.New("记录不存在,或者状态相同")
	}
	return nil
}

// Remove 非真正删除，而是解绑
func (s *sStoreBank) Remove(ctx context.Context, in *model.StoreBankRemoveInput) (err error) {
	bank, err := dao.StoreBankCard.FindOne(ctx, nil, &do.StoreBankCard{
		BankId:   in.BankId,
		StoreId:  in.StoreId,
		IsUnbind: false,
	})
	if err != nil || bank == nil {
		return gerror.New("记录不存在")
	}
	_, err = dao.StoreBankCard.Edit(ctx, in.BankId, &do.StoreBankCard{IsUnbind: true})
	return err
}

// InitOnline 初始化在线账号
func (s *sStoreBank) InitOnline(ctx context.Context, in *model.StoreBankInitOnlineInput) (err error) {
	return s.initAccount(ctx, &initAccountInput{
		StoreId:                 in.StoreId,
		UserId:                  in.UserId,
		CardNo:                  in.CardCode,
		CardName:                in.CardName,
		CardCode:                in.CardCode,
		BankName:                "易宝支付",
		SettlementAccountTypeId: consts.SettlementAccountTypeYopPay,
		TypeId:                  "online",
		IsDefault:               true,
	})
}

// InitOffline 初始化现金账户
func (s *sStoreBank) InitOffline(ctx context.Context, in *model.StoreBankInitOfflineInput) (err error) {
	return s.initAccount(ctx, &initAccountInput{
		StoreId:                 in.StoreId,
		UserId:                  in.UserId,
		CardName:                "现金账户",
		SettlementAccountTypeId: consts.SettlementAccountTypeCash,
		TypeId:                  "offline",
		IsDefault:               true,
	})
}

// InitOnlineBalance 初始化余额账户
func (s *sStoreBank) InitOnlineBalance(ctx context.Context, in *model.StoreBankInitOfflineBalanceInput) (err error) {
	return s.initAccount(ctx, &initAccountInput{
		StoreId:                 in.StoreId,
		UserId:                  in.UserId,
		CardName:                "余额账户",
		SettlementAccountTypeId: consts.SettlementAccountTypeBalance,
		TypeId:                  "online",
		IsDefault:               true,
	})
}

type initAccountInput struct {
	StoreId                 uint
	UserId                  uint
	CardNo                  string
	BankName                string
	CardName                string
	CardCode                string
	SettlementAccountTypeId int
	TypeId                  string
	IsDefault               bool
}

// InitAccount 初始化账号
func (s *sStoreBank) initAccount(ctx context.Context, in *initAccountInput) (err error) {
	where := &do.StoreBankCard{
		StoreId:                 in.StoreId,
		SettlementAccountTypeId: in.SettlementAccountTypeId,
	}
	if in.CardCode != "" {
		where.CardCode = in.CardCode
	}
	b, err := dao.StoreBankCard.FindOne(ctx, nil, where)
	if err != nil {
		return err
	}
	if b != nil {
		return nil
	}

	return dao.StoreBankCard.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var lastId int64
		cardNo := in.CardNo
		if len(cardNo) > 10 {
			cardNo = cardNo[len(cardNo)-10:]
		}
		lastId, err = dao.StoreBankCard.Add(ctx, &do.StoreBankCard{
			StoreId:                 in.StoreId,
			UserId:                  in.UserId,
			CardNo:                  cardNo,
			CardName:                in.CardName,
			BankName:                in.BankName,
			CardCode:                in.CardCode,
			BingTime:                gtime.Now(),
			SettlementAccountTypeId: in.SettlementAccountTypeId,
			TypeId:                  in.TypeId,
			IsDefault:               in.IsDefault,
			Enable:                  true,
		})
		if err != nil {
			return err
		}
		if in.CardNo == "" {
			_, err = dao.StoreBankCard.Edit(ctx, lastId, &do.StoreBankCard{
				CardNo:   fmt.Sprintf("c_%.5d", lastId),
				CardCode: fmt.Sprintf("%.5d", lastId),
			})
		}
		return err
	})
}
