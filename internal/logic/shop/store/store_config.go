package store

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	Registry map[string]*entity.StoreConfig = make(map[string]*entity.StoreConfig)
)

type sStoreConfig struct{}

func init() {
	service.RegisterStoreConfig(New())
}

func New() *sStoreConfig {
	return &sStoreConfig{}
}

func (s *sStoreConfig) GetBool(ctx context.Context, id any, defaultValue bool) (res bool) {
	config, err := s.Get(ctx, id)

	if err != nil || config == nil {
		return defaultValue
	}

	return gconv.Bool(config.Value)
}

func (s *sStoreConfig) GetStr(ctx context.Context, id any, defaultValue string) (res string) {
	config, err := s.Get(ctx, id)

	if err != nil || config == nil {
		return defaultValue
	}

	return config.Value
}

func (s *sStoreConfig) GetInt(ctx context.Context, id any, defaultValue int) (res int) {
	config, err := s.Get(ctx, id)

	if err != nil || config == nil {
		return defaultValue
	}

	return gconv.Int(config.Value)
}

func (s *sStoreConfig) GetInt64(ctx context.Context, id any, defaultValue int64) (res int64) {
	config, err := s.Get(ctx, id)

	if err != nil || config == nil {
		return defaultValue
	}

	return gconv.Int64(config.Value)
}

func (s *sStoreConfig) GetUint(ctx context.Context, id any, defaultValue uint) (res uint) {
	config, err := s.Get(ctx, id)

	if err != nil || config == nil {
		return defaultValue
	}

	return gconv.Uint(config.Value)
}

func (s *sStoreConfig) GetFloat(ctx context.Context, id any, defaultValue float64) (res float64) {
	config, err := s.Get(ctx, id)

	if err != nil || config == nil {
		return defaultValue
	}

	return gconv.Float64(config.Value)
}

// Get 读取属性
func (s *sStoreConfig) Get(ctx context.Context, id any) (config *entity.StoreConfig, err error) {
	if value, ok := Registry[id.(string)]; ok {
		config = value
	} else {
		var list []*entity.StoreConfig
		list, err = s.Gets(ctx, id)

		if err != nil {
			return nil, err
		}

		if len(list) > 0 {
			config = list[0]

			Registry[config.Key] = config
		}
	}

	return config, err
}

// Gets 读取多条属性
func (s *sStoreConfig) Gets(ctx context.Context, id any) (list []*entity.StoreConfig, err error) {
	err = dao.StoreConfig.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreConfig) Find(ctx context.Context, in *model.StoreConfigListInput) (out []*entity.StoreConfig, err error) {
	return dao.StoreConfig.Find(ctx, &in.BaseList, in.Where)
}

// List 分页读取
func (s *sStoreConfig) List(ctx context.Context, in *model.StoreConfigListInput) (out *model.StoreConfigListOutput, err error) {
	out, err = dao.StoreConfig.List(ctx, &in.BaseList, in.Where)

	return out, err
}

// Add 新增
func (s *sStoreConfig) Add(ctx context.Context, in *do.StoreConfig) (lastInsertId interface{}, err error) {
	_, err = dao.StoreConfig.Add(ctx, in)
	if err != nil {
		return "", err
	}
	return in.Key, err
}

// Edit 编辑
func (s *sStoreConfig) Edit(ctx context.Context, in *do.StoreConfig) (affected int64, err error) {
	_, err = dao.StoreConfig.Edit(ctx, in.Key, in)

	if err != nil {
		return 0, err
	}

	return
}

// Save 保存
func (s *sStoreConfig) Save(ctx context.Context, in *do.StoreConfig) (affected int64, err error) {
	affected, err = dao.StoreConfig.Save(ctx, in)

	if err != nil {
		return 0, err
	}

	return
}

// Remove 删除多条记录模式
func (s *sStoreConfig) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreConfig.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	delete(Registry, id.(string))

	return affected, err
}

// GetCreditAmount 获取赊账额度
func (s *sStoreConfig) GetCreditAmount(ctx context.Context, in *model.StoreConfigInput) (res float64, err error) {
	where := do.StoreConfig{
		Key:             "pay.credit_amount",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
	}
	config, err := dao.StoreConfig.FindOne(ctx, &ml.BaseList{}, where)

	if err != nil || config == nil {
		return 0, err
	}

	return gconv.Float64(config.Value), nil
}

// SetCreditAmount 设置赊账额度
func (s *sStoreConfig) SetCreditAmount(ctx context.Context, in *model.StoreConfigEditInput) (err error) {
	affected, err := dao.StoreConfig.EditWhere(ctx, nil, do.StoreConfig{
		Value: in.Value,
	}, do.StoreConfig{
		Key:             "pay.credit_amount",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
	})

	if err != nil {
		return err
	}

	if affected == 0 {
		err = s.CreateCreditAmount(ctx, in)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateCreditAmount 创建赊账额度的配置项
func (s *sStoreConfig) CreateCreditAmount(ctx context.Context, in *model.StoreConfigEditInput) (err error) {
	affected, err := dao.StoreConfig.Add(ctx, do.StoreConfig{
		Key:             "pay.credit_amount",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
		Value:           in.Value,
	})

	if err != nil || affected < 0 {
		return err
	}

	return nil
}

// GetSettlementType 获取结算方式
func (s *sStoreConfig) GetSettlementType(ctx context.Context, in *model.StoreConfigInput) (res string, err error) {
	where := do.StoreConfig{
		Key:             "pay.settlement_type",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
	}
	config, err := dao.StoreConfig.FindOne(ctx, &ml.BaseList{}, where)

	if err != nil || config == nil {
		return consts.SETTLEMENT_TYPE_NON_FIXED_TERM_PAY, err
	}

	return gconv.String(config.Value), nil
}

// SetSettlementType 设置结算方式
func (s *sStoreConfig) SetSettlementType(ctx context.Context, in *model.StoreConfigEditInput) (err error) {
	affected, err := dao.StoreConfig.EditWhere(ctx, nil, do.StoreConfig{
		Value: in.Value,
	}, do.StoreConfig{
		Key:             "pay.settlement_type",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
	})

	if err != nil {
		return err
	}

	if affected == 0 {
		err = s.CreateSettlementType(ctx, in)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateSettlementType 创建结算方式的配置项
func (s *sStoreConfig) CreateSettlementType(ctx context.Context, in *model.StoreConfigEditInput) (err error) {
	affected, err := dao.StoreConfig.Add(ctx, do.StoreConfig{
		Key:             "pay.settlement_type",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
		Value:           in.Value,
	})

	if err != nil || affected < 0 {
		return err
	}

	return nil
}

// GetOrderAutoAudit 获取订单自动审核的状态
func (s *sStoreConfig) GetOrderAutoAudit(ctx context.Context, in *model.StoreConfigInput) (res bool, err error) {
	where := do.StoreConfig{
		Key:             "order.auto_audit",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
	}
	config, err := dao.StoreConfig.FindOne(ctx, &ml.BaseList{}, where)

	if err != nil || config == nil {
		return false, err
	}

	return gconv.Bool(config.Value), nil
}

// SetOrderAutoAudit 设置订单自动审核的状态
func (s *sStoreConfig) SetOrderAutoAudit(ctx context.Context, in *model.StoreConfigEditInput) (err error) {
	affected, err := dao.StoreConfig.EditWhere(ctx, nil, do.StoreConfig{
		Value: in.Value,
	}, do.StoreConfig{
		Key:             "order.auto_audit",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
	})

	if err != nil {
		return err
	}

	if affected == 0 {
		err = s.CreateOrderAutoAudit(ctx, in)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateOrderAutoAudit 创建订单自动审核的状态的配置项
func (s *sStoreConfig) CreateOrderAutoAudit(ctx context.Context, in *model.StoreConfigEditInput) (err error) {
	affected, err := dao.StoreConfig.Add(ctx, do.StoreConfig{
		Key:             "order.auto_audit",
		MyStoreId:       in.MyStoreId,
		CustomerStoreId: in.CustomerStoreId,
		Value:           in.Value,
	})

	if err != nil || affected < 0 {
		return err
	}

	return nil
}

// MyPaymentType 获取我的结算信息（供应商自身的配置）
func (s *sStoreConfig) MyPaymentType(ctx context.Context, storeId uint) (out *model.StoreConfigPaymentTypeOutput, err error) {
	out = &model.StoreConfigPaymentTypeOutput{
		IsEnableDeliveryPay:  false,
		IsEnableOnlinePay:    true,
		IsEnableMoneyPay:     true,
		IsEnableCreditPay:    true,
		IsEnableWechatPay:    true,
		IsEnableAlipayPay:    true,
		IsEnableBankTransfer: true,
		IsEnableOfflinePay:   true,
	}
	err = dao.StoreConfig.ScanToStruct(ctx, func(m *gdb.Model) *gdb.Model {
		return m.Where(&do.StoreConfig{
			MyStoreId:       storeId,
			CustomerStoreId: 0,
		})
	}, out)
	return out, err
}

// UpdateIsEnablePay 更新货到付款的开关（供应商自身的配置）
func (s *sStoreConfig) UpdateIsEnablePay(ctx context.Context, in *model.StoreUpdateIsEnablePayInput) (err error) {
	_, err = dao.StoreConfig.SaveFromStruct(ctx, &do.StoreConfig{MyStoreId: in.StoreId, CustomerStoreId: 0, Datatype: "radio", Type: "s2b"}, in)
	return err
}

// GetPaymentType 获取支付方式
func (s *sStoreConfig) GetPaymentType(ctx context.Context, in *model.StoreConfigInput) (typeId, channel []uint, err error) {
	myPayment, errMy := s.MyPaymentType(ctx, in.MyStoreId)
	if errMy != nil {
		return []uint{}, []uint{}, errMy
	}
	defer func() {
		typeIdMap := make(map[uint]struct{})
		if myPayment.IsEnableMoneyPay {
			channel = append(channel, consts.PAYMENT_CHANNEL_MONEY)
			typeIdMap[consts.PAYMENT_TYPE_ONLINE] = struct{}{}
		}
		if myPayment.IsEnableAlipayPay {
			channel = append(channel, consts.PAYMENT_CHANNEL_ALIPAY)
			typeIdMap[consts.PAYMENT_TYPE_ONLINE] = struct{}{}
		}
		if myPayment.IsEnableWechatPay {
			channel = append(channel, consts.PAYMENT_CHANNEL_WECHAT)
			typeIdMap[consts.PAYMENT_TYPE_ONLINE] = struct{}{}
		}
		if myPayment.IsEnableBankTransfer {
			channel = append(channel, consts.PAYMENT_CHANNEL_BANK_TRANSFER)
			typeIdMap[consts.PAYMENT_TYPE_ONLINE] = struct{}{}
		}
		if myPayment.IsEnableOfflinePay {
			channel = append(channel, consts.PAYMENT_CHANNEL_OFFLINE)
			typeIdMap[consts.PAYMENT_TYPE_OFFLINE] = struct{}{}
		}
		if myPayment.IsEnableCreditPay {
			channel = append(channel, consts.PAYMENT_CHANNEL_CREDIT)
			typeIdMap[consts.PAYMENT_TYPE_CREDIT] = struct{}{}
		}
		if myPayment.IsEnableDeliveryPay {
			channel = append(channel, consts.PAYMENT_CHANNEL_DELIVER)
			typeIdMap[consts.PAYMENT_TYPE_DELIVER] = struct{}{}
		}
		for k := range typeIdMap {
			typeId = append(typeId, k)
		}
	}()

	cfgVar, err := dao.StoreConfig.GetValue(ctx, "pay.settlement_type", in.MyStoreId, in.CustomerStoreId)
	if err != nil {
		return []uint{}, []uint{}, err
	}
	if cfgVar == nil {
		return
	}
	config := cfgVar.String()

	//1.未对客户专门设置结算方式，采用店铺通用配置
	//2.对客户专门设置结算方式，但配置的是不固定期结算，也采用店铺通用配置
	//3.有对客户专门做了配置，则店铺配置+专门配置都有，才生效
	if config == consts.SETTLEMENT_TYPE_NON_FIXED_TERM_PAY {
		return
	}
	if config == consts.SETTLEMENT_TYPE_PAY_FIRST {
		//指定了先款后付的结算方式
		myPayment.IsEnableDeliveryPay = false
		myPayment.IsEnableCreditPay = false
	} else if config == consts.SETTLEMENT_TYPE_PAY_AFTER_DELIVERY {
		//指定了货到付款的结算方式
		myPayment = &model.StoreConfigPaymentTypeOutput{IsEnableDeliveryPay: myPayment.IsEnableDeliveryPay}
	} else {
		// 其余场景，均为赊账方式
		myPayment = &model.StoreConfigPaymentTypeOutput{IsEnableCreditPay: myPayment.IsEnableCreditPay}
	}
	return
}
