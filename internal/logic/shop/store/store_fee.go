package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gstructs"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sStoreFee struct{}

func init() {
	service.RegisterStoreFee(NewStoreFee())
}

func NewStoreFee() *sStoreFee {
	return &sStoreFee{}
}

// Get 查询一条记录
func (s *sStoreFee) Get(ctx context.Context, id any) (out *entity.StoreFee, err error) {
	var entities []*entity.StoreFee
	entities, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(entities) > 0 {
		return entities[0], nil
	}

	return nil, nil
}

// Gets 读取多条兑换码
func (s *sStoreFee) Gets(ctx context.Context, id any) (list []*entity.StoreFee, err error) {
	list, err = dao.StoreFee.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// Find 查询数据
func (s *sStoreFee) Find(ctx context.Context, in *do.StoreFeeListInput) (out []*entity.StoreFee, err error) {
	out, err = dao.StoreFee.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreFee) List(ctx context.Context, in *do.StoreFeeListInput) (out *do.StoreFeeListOutput, err error) {
	out, err = dao.StoreFee.List(ctx, in)

	return out, err
}

// Remove 删除多条记录模式
func (s *sStoreFee) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreFee.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// UpdateState 更新费用服务状态
func (s *sStoreFee) UpdateState(ctx context.Context, feeId int64, state model.FeeStateEnum) error {
	errTx := dao.StoreFeeApply.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		e, errGet := s.Get(ctx, feeId)
		if errGet != nil {
			return errGet
		}
		if model.FeeStateEnum(e.State) != consts.FeeStateWait {
			return errors.New("该申请已审核")
		}
		// 审核通过
		_, errEdit := dao.StoreFee.Edit(ctx, feeId, &do.StoreFee{
			State: state,
		})
		if errEdit != nil {
			return errEdit
		}
		if state == consts.FeeStatePass {
			// 更新store_config
			if err := s.saveStoreFee(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
	return errTx
}

// saveStoreFee 保存费用配置
func (s *sStoreFee) saveStoreFee(ctx context.Context, in *entity.StoreFee) error {
	if g.IsEmpty(in.Detail) {
		return nil
	}
	storeFee, errGetStoreFee := s.GetStoreFee(ctx, in.StoreId)
	if errGetStoreFee != nil {
		return errGetStoreFee
	}

	if model.FeeSrvIdEnum(in.SrvId) == consts.FeeSrvIdPlatformFee {
		cfg := model.PlatformFee{}
		if err := gconv.Scan(in.Detail, &cfg); err != nil {
			return err
		}
		if err := gconv.Scan(cfg, &storeFee); err != nil {
			return err
		}
	}
	if model.FeeSrvIdEnum(in.SrvId) == consts.FeeSrvIdBaseSrvFee {
		cfg := model.BaseSrvFee{}
		if err := gconv.Scan(in.Detail, &cfg); err != nil {
			return err
		}
		if err := gconv.Scan(cfg, &storeFee); err != nil {
			return err
		}
	}
	if model.FeeSrvIdEnum(in.SrvId) == consts.FeeSrvIdDepositFee {
		cfg := model.DepositFee{}
		if err := gconv.Scan(in.Detail, &cfg); err != nil {
			return err
		}
		if err := gconv.Scan(cfg, &storeFee); err != nil {
			return err
		}
	}

	helper := func(cfg model.FeeSrv) []*do.StoreConfig {
		// 获取两个对象的反射值
		at := reflect.TypeOf(cfg)
		av := reflect.ValueOf(cfg)
		data := make([]*do.StoreConfig, 0)
		for i := 0; i < at.NumField(); i++ {
			fieldKey := at.Field(i).Tag.Get("key")
			desc := at.Field(i).Tag.Get("desc")
			d := do.StoreConfig{
				Key:             fieldKey,
				CustomerStoreId: in.StoreId,
				Title:           desc,
				Datatype:        nil,
				Value:           av.Field(i).Interface(),
				Type:            "y2s",
				Note:            "费用订阅",
			}
			switch at.Field(i).Type.Kind() {
			case reflect.Bool:
				d.Datatype = "radio"
			case reflect.String:
				d.Datatype = "text"
			case reflect.Int, reflect.Uint, reflect.Int64, reflect.Float64, reflect.Float32:
				d.Datatype = "number"
			case reflect.Ptr:
				if at.Field(i).Type.Elem().String() == "gtime.Time" {
					d.Datatype = "datetime"
				}
			default:
				continue
			}
			data = append(data, &d)
		}

		return data
	}
	data := helper(*storeFee)
	if _, err := dao.StoreConfig.Save(ctx, data); err != nil {
		return nil
	}
	return nil
}
func (s *sStoreFee) checkParams(ctx context.Context, in *model.FeeSrvAddInput) error {
	//if !in.Cfg.PlatformFeeEnable && !in.Cfg.BaseSrvFeeEnable && !in.Cfg.DepositEnable {
	//	return errors.New("至少选择一个服务")
	//}
	checkStamp := func(a int64) bool {
		return a >= 1e9 && a < 1e10
	}
	if in.Cfg.PlatformFeeEnable {
		st := gtime.New(in.Cfg.PlatformFeeStartAt)
		et := gtime.New(in.Cfg.PlatformFeeEndAt)
		if st.IsZero() {
			return errors.New("平台使用费生效日期不能为空")
		}
		if et.IsZero() {
			return errors.New("平台使用费截止日期不能为空")
		}

		if !checkStamp(in.Cfg.PlatformFeeStartAt) {
			return errors.New("平台使用费生效日期格式不正确")
		}
		if !checkStamp(in.Cfg.PlatformFeeEndAt) {
			return errors.New("平台使用费截止日期格式不正确")
		}
		if st.After(et) {
			return errors.New("平台使用费生效日期不能晚于截止日期")
		}

		if in.Cfg.AccountMax <= 0 {
			return errors.New("账号最大数不能小于0")
		}
	}
	if in.Cfg.BaseSrvFeeEnable {
		//st := gtime.New(in.Cfg.BaseSrvFeeStartAt)
		//et := gtime.New(in.Cfg.BaseSrvFeeEndAt)
		//if st.IsZero() {
		//	return errors.New("平台基础服务费生效日期不能为空")
		//}
		//if et.IsZero() {
		//	return errors.New("平台基础服务费截止日期不能为空")
		//}
		//if !checkStamp(in.Cfg.BaseSrvFeeStartAt) {
		//	return errors.New("平台基础服务费生效日期格式不正确")
		//}
		//if !checkStamp(in.Cfg.BaseSrvFeeEndAt) {
		//	return errors.New("平台基础服务费截止日期格式不正确")
		//}
		//if st.After(et) {
		//	return errors.New("平台基础服务费生效日期不能晚于截止日期")
		//}

		//if in.Cfg.BaseSrvFeeRate < 0 || in.Cfg.BaseSrvFeeWxB2BRate < 0 {
		//	return errors.New("诚信经营保证金不能小于0")
		//}
	}
	if in.Cfg.DepositEnable {
		if in.Cfg.DepositAmount <= 0 {
			return errors.New("诚信经营保证金不能小于0")
		}
	}
	return nil
}

// Add 新增费用服务
func (s *sStoreFee) Add(ctx context.Context, in *model.FeeSrvAddInput) error {
	if err := s.checkParams(ctx, in); err != nil {
		return err
	}

	errTx := dao.StoreFee.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := s.addPlatformFee(ctx, in); err != nil {
			return err
		}
		if err := s.addBaseSrvFee(ctx, in); err != nil {
			return err
		}
		if err := s.addDepositFee(ctx, in); err != nil {
			return err
		}
		return nil
	})
	return errTx
}

// checkTimeOverlap 检查时间是否重叠
func (s *sStoreFee) checkTimeOverlap(ctx context.Context, in *do.StoreFee) error {
	q := dao.StoreFee.Ctx(ctx).Where(dao.StoreFee.Columns().StoreId, in.StoreId).
		Where(dao.StoreFee.Columns().State, consts.FeeStateWait).
		Where(dao.StoreFee.Columns().SrvId, in.SrvId)

	q1 := dao.StoreFee.Ctx(ctx).Builder().WhereOr(
		dao.StoreFee.Ctx(ctx).Builder().
			WhereLTE(dao.StoreFee.Columns().StartAt, in.StartAt).
			WhereGT(dao.StoreFee.Columns().EndAt, in.StartAt),
	).WhereOr(
		dao.StoreFee.Ctx(ctx).Builder().
			WhereLTE(dao.StoreFee.Columns().StartAt, in.EndAt).
			WhereGT(dao.StoreFee.Columns().EndAt, in.EndAt),
	).WhereOr(
		dao.StoreFee.Ctx(ctx).Builder().
			WhereGTE(dao.StoreFee.Columns().StartAt, in.StartAt).
			WhereLT(dao.StoreFee.Columns().StartAt, in.EndAt),
	).WhereOr(
		dao.StoreFee.Ctx(ctx).Builder().
			WhereGTE(dao.StoreFee.Columns().EndAt, in.StartAt).
			WhereLT(dao.StoreFee.Columns().EndAt, in.EndAt),
	)
	num, err := q.Where(q1).Count()

	if err != nil {
		return err
	}
	if num > 0 {
		return gerror.New("费用生效区间不能重叠")
	}

	return nil
}
func (s *sStoreFee) addPlatformFee(ctx context.Context, in *model.FeeSrvAddInput) (int64, error) {
	if !in.Cfg.PlatformFeeEnable {
		return 0, nil
	}
	data := &do.StoreFee{
		StoreId: in.StoreId,
		State:   consts.FeeStateWait,
		SrvId:   consts.FeeSrvIdPlatformFee,
		Detail:  gconv.String(in.Cfg.PlatformFee),
		IsTrial: in.Cfg.PlatformFee.PlatformFeeIsTrial,
	}
	n, errCount := dao.StoreFee.Count(ctx, &do.StoreFeeListInput{
		Where: do.StoreFee{StoreId: data.StoreId, SrvId: data.SrvId, State: consts.FeeApplyStateWait},
	})
	if errCount != nil {
		return 0, errCount
	}
	if n > 0 {
		return 0, gerror.New("当前供应商有申请未处理，请耐心等待")
	}
	//if err := s.checkTimeOverlap(ctx, data); err != nil {
	//	return err
	//}
	id, err := dao.StoreFee.Add(ctx, data)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *sStoreFee) addBaseSrvFee(ctx context.Context, in *model.FeeSrvAddInput) error {
	if !in.Cfg.BaseSrvFeeEnable {
		return nil
	}

	data := &do.StoreFee{
		StoreId: in.StoreId,
		State:   consts.FeeStateWait,
		SrvId:   consts.FeeSrvIdBaseSrvFee,
		Detail:  gconv.String(in.Cfg.BaseSrvFee),
	}
	n, errCount := dao.StoreFee.Count(ctx, &do.StoreFeeListInput{
		Where: do.StoreFee{StoreId: data.StoreId, SrvId: data.SrvId, State: consts.FeeApplyStateWait},
	})
	if errCount != nil {
		return errCount
	}
	if n > 0 {
		return gerror.New("当前供应商有申请未处理，请耐心等待")
	}
	//if err := s.checkTimeOverlap(ctx, data); err != nil {
	//	return err
	//}
	_, err := dao.StoreFee.Add(ctx, data)
	if err != nil {
		return err
	}
	return nil
}

func (s *sStoreFee) addDepositFee(ctx context.Context, in *model.FeeSrvAddInput) error {
	if !in.Cfg.DepositEnable {
		return nil
	}

	data := &do.StoreFee{
		StoreId: in.StoreId,
		SrvId:   consts.FeeSrvIdDepositFee,
		Detail:  gconv.String(in.Cfg.DepositFee),
	}
	n, errCount := dao.StoreFee.Count(ctx, &do.StoreFeeListInput{
		Where: do.StoreFee{StoreId: data.StoreId, SrvId: data.SrvId, State: consts.FeeApplyStateWait},
	})
	if errCount != nil {
		return errCount
	}
	if n > 0 {
		return gerror.New("当前供应商有申请未处理，请耐心等待")
	}
	_, err := dao.StoreFee.Add(ctx, data)
	if err != nil {
		return err
	}
	return nil
}

// AddPcTrialRecord 添加pc试用申请
func (s *sStoreFee) AddPcTrialRecord(ctx context.Context, storeId uint) error {
	n, errCount := dao.StoreFee.Count(ctx, &do.StoreFeeListInput{Where: do.StoreFee{
		StoreId: storeId, IsTrial: true, SrvId: consts.FeeSrvIdPlatformFee,
	}})
	if errCount != nil {
		return errCount
	}
	if n > 0 {
		return nil
	}

	in := &model.FeeSrvAddInput{
		Cfg: &model.FeeSrvAddCfg{
			PlatformFee: model.PlatformFee{
				PlatformFeeEnable:  true,
				PlatformFeeIsTrial: true,
				PlatformFeeStartAt: gtime.Now().Unix(),
				PlatformFeeEndAt:   gtime.Now().Unix() + 31*24*3600,
				AccountMax:         AccountMax,
			},
		},
		StoreId: storeId,
	}
	id, err := s.addPlatformFee(ctx, in)
	if err != nil {
		return err
	}
	if id > 0 {
		if err := s.UpdateState(ctx, id, consts.FeeStatePass); err != nil {
			return err
		}
	}
	return nil
}

// SetDefaultAccountMax 创建供应商时，设置默认账号最大数量
func (s *sStoreFee) SetDefaultAccountMax(ctx context.Context, storeId uint) error {
	return dao.StoreConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.StoreConfig.Save(ctx, &do.StoreConfig{
			Key:             "fee.default_account_max",
			CustomerStoreId: storeId,
			Title:           "默认最大账号数",
			Datatype:        "number",
			Value:           DefaultAccountMax,
			Type:            "y2s",
			Note:            "费用订阅",
		})
		return err
	})
}

// GetAccountMax 获取账号最大数量
func (s *sStoreFee) GetAccountMax(ctx context.Context, storeId uint) (int, error) {
	v, err := s.GetStoreFee(ctx, storeId)

	if err != nil {
		return 0, err
	}
	d := DefaultAccountMax
	if v == nil {
		return d, nil
	}
	// 如果软件和存储都不启用，则返回默认账号最大数量
	if !v.PlatformFeeEnable {
		if v.DefaultAccountMax > 0 {
			d = int(v.DefaultAccountMax)
		}
		return d, nil
	}
	if !s.checkTimeValid(ctx, v) {
		return d, nil
	}
	if v.AccountMax > 0 {
		return int(v.AccountMax), nil
	}
	return d, nil
}

// GetAccountMax 获取账号最大数量
func (s *sStoreFee) checkTimeValid(ctx context.Context, in *model.FeeSrv) bool {
	if !in.PlatformFeeEnable {
		return false
	}
	// 未生效
	if gtime.Now().Unix() < in.PlatformFeeStartAt {
		return false
	}
	// 如果过期
	if in.PlatformFeeEndAt != -1 && gtime.Now().Unix() > in.PlatformFeeEndAt {
		return false
	}
	return true
}

// CheckAccountGtMax 检查账号是否超过最大数量
func (s *sStoreFee) CheckAccountGtMax(ctx context.Context, storeId uint) error {
	n, err := dao.StoreEmployee.Count(ctx, &do.StoreEmployeeListInput{
		Where: do.StoreEmployee{
			StoreId: storeId,
		},
	})
	if err != nil {
		return err
	}
	mx, errMax := s.GetAccountMax(ctx, storeId)
	if errMax != nil {
		return errMax
	}
	if n >= mx {
		return gerror.Newf("当前账号数量不能超过超过最大值[%d]", mx)
	}
	return nil
}

// GetDefaultAccountMax 获取默认账号最大数量
func (s *sStoreFee) GetDefaultAccountMax(ctx context.Context, storeId uint) (int, error) {
	v, err := dao.StoreConfig.GetValue(ctx, "fee.default_account_max", 0, storeId)
	if err != nil {
		return 0, err
	}
	if v == nil || v.Int() == 0 {
		return DefaultAccountMax, nil
	}
	return v.Int(), nil
}

// CheckUsePc 检查是否能够试用pc专业版
func (s *sStoreFee) CheckUsePc(ctx context.Context, storeId uint) (bool, error) {
	v, err := s.GetStoreFee(ctx, storeId)

	if err != nil {
		return false, err
	}
	// 如果软件和存储都不启用，则返回默认账号最大数量
	if !v.PlatformFeeEnable {
		return false, nil
	}
	if !s.checkTimeValid(ctx, v) {
		return false, nil
	}
	return true, nil
}

// GetStoreFee 获取付费配置
func (s *sStoreFee) GetStoreFee(ctx context.Context, storeId uint) (*model.FeeSrv, error) {
	out := &model.FeeSrv{}
	err := dao.StoreConfig.ScanToStruct(ctx, func(m *gdb.Model) *gdb.Model {
		return m.Where(&do.StoreConfig{
			CustomerStoreId: storeId,
		}).WhereNot(dao.StoreConfig.Columns().Value, "")
	}, out)

	return out, err
}

// GetPlatformFee 获取软件付费配置
func (s *sStoreFee) GetPlatformFee(ctx context.Context, storeId uint) (*model.PlatformFee, error) {
	out := &model.PlatformFee{}
	v, err := s.GetStoreFee(ctx, storeId)
	if err != nil {
		return nil, err
	}
	if err := gconv.Scan(v, out); err != nil {
		return nil, err
	}
	return out, err
}

// GetBaseSrvFee 获取基础服务费用
func (s *sStoreFee) GetBaseSrvFee(ctx context.Context, storeId uint) (*model.BaseSrvFee, error) {
	out := &model.BaseSrvFee{}
	v, err := s.GetStoreFee(ctx, storeId)
	if err != nil {
		return nil, err
	}
	if err := gconv.Scan(v, out); err != nil {
		return nil, err
	}
	return out, err
}

// ConvPayChannel 转换支付渠道
func (s *sStoreFee) ConvPayChannel(in *model.ConvPayChannelInput) model.YlPayChannelEnum {
	switch in.PaymentChannelId {
	case consts.PAYMENT_CHANNEL_WECHAT:
		if in.IsWechatB2B {
			return consts.YlPayChannelWechatB2B
		}
		return consts.YlPayChannelWechatB2C
	case consts.PAYMENT_CHANNEL_ALIPAY:
		return consts.YlPayChannelAlipay
	case consts.PAYMENT_CHANNEL_MONEY:
		return consts.YlPayChannelBalance
	case consts.PAYMENT_CHANNEL_BANK_TRANSFER:
		return consts.YlPayChannelBank
	}
	return ""
}

func (s *sStoreFee) GetYlPayRatioCfg(ctx context.Context, channel model.YlPayChannelEnum, storeId uint) (*model.YlPayRatioCfg, error) {
	// 入驻合作商在平台进行的交易，通过平台服务获得现款的部分，按照成交核定的金额，平台收取1%-1.3%作为“交易服务费”。
	// 如果买家基于微信B2B进行支付，但买家未通过微信小店的认证，其与合作商进行的交易按1.3%作为“交易服务费”。如买家通过了微信小店的认证，平台收取1%作为“交易服务费”。
	out := &model.YlPayRatioCfg{
		YlBaseSrvRatio:  0.013, // 未设置，使用最高值
		PayChannelRatio: 0.025,
	}

	val, errGetValue := dao.ConfigBase.GetValue(ctx, fmt.Sprintf("fee.%s", channel))
	if errGetValue != nil {
		return nil, errGetValue
	}
	if val == nil {
		return nil, errors.New("该支付渠道的技术服务费未设置")
	} else {
		out.PayChannelRatio = val.Float64()
	}

	val, errGetValue = dao.StoreConfig.GetValue(ctx, fmt.Sprintf("fee.%s", channel), 0, storeId)
	if errGetValue != nil {
		return nil, errGetValue
	}
	if val != nil {
		out.YlBaseSrvRatio = decimal.NewFromFloat(val.Float64()).Div(decimal.NewFromInt(100)).InexactFloat64()
	}

	return out, nil
}

// GetPlatformFee 获取平台费用
func (s *sStoreFee) findSrvFee(ctx context.Context, storeId uint, srvId model.FeeSrvIdEnum) ([]*entity.StoreFee, error) {
	res := make([]*entity.StoreFee, 0)
	n := gtime.Now().Unix()
	err := dao.StoreFee.Ctx(ctx).Where(dao.StoreFee.Columns().StoreId, storeId).
		Where(dao.StoreFee.Columns().State, consts.FeeStateWait).
		Where(dao.StoreFee.Columns().SrvId, srvId).
		WhereLTE(dao.StoreFee.Columns().StartAt, n).
		WhereGT(dao.StoreFee.Columns().EndAt, n).Scan(&res)

	if err != nil {
		return nil, err
	}

	return res, nil
}
func (s *sStoreFee) buildStoreFeeSrvListQuery(ctx context.Context, in *model.StoreFeeSrvListInput) *do.StoreFeeListInput {
	req := &do.StoreFeeListInput{
		BaseList: in.BaseList,
	}
	req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		Column: dao.StoreFee.Columns().StoreId,
		Val:    in.StoreId,
		Symbol: ml.EQ,
	})

	if !g.IsEmpty(in.SrvId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFee.Columns().SrvId,
			Val:    in.SrvId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFee.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFee.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	return req
}

// GetStoreFeeSrvList 获取费用订阅申请列表
func (s *sStoreFee) GetStoreFeeSrvList(ctx context.Context, in *model.StoreFeeSrvListInput) (*model.StoreFeeSrvListOutput, error) {
	q := s.buildStoreFeeSrvListQuery(ctx, in)

	list, err := dao.StoreFee.List(ctx, q)
	if err != nil {
		return nil, err
	}

	out := &model.StoreFeeSrvListOutput{}
	if errScan := gconv.Scan(list, &out); errScan != nil {
		return nil, errScan
	}

	if len(out.Items) == 0 {
		return out, nil
	}

	if err := s.injectStoreFeeSrvListStore(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectStoreFeeSrvListCfg(ctx, in, out); err != nil {
		return nil, err
	}

	return out, nil
}

// injectStoreFeeSrvListStore 获取店铺信息
func (s *sStoreFee) injectStoreFeeSrvListStore(ctx context.Context, out *model.StoreFeeSrvListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].StoreId)
	}

	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}

	for _, vo := range out.Items {
		if _, ok := storeBaseMap[vo.StoreId]; ok {
			vo.SellerStore = storeBaseMap[vo.StoreId]
		}
	}

	return nil
}

// injectStoreFeeSrvListCfg 注入配置信息
func (s *sStoreFee) injectStoreFeeSrvListCfg(ctx context.Context, in *model.StoreFeeSrvListInput, out *model.StoreFeeSrvListOutput) error {
	for _, vo := range out.Items {
		if !g.IsEmpty(vo.Detail) {
			if err := gconv.Scan(vo.Detail, &vo.Cfg); err != nil {
				return err
			}
			vo.Detail = ""
		}
	}

	return nil
}

func (s *sStoreFee) buildStoreFeeListQuery(ctx context.Context, in *model.StoreFeeListInput) *do.StoreInfoListInput {
	req := &do.StoreInfoListInput{
		BaseList: in.BaseList,
	}
	req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		Column: "sb." + dao.StoreBase.Columns().StoreType,
		Val:    consts.StoreTypeSeller,
		Symbol: ml.EQ,
	})
	if !g.IsEmpty(in.StoreId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "si." + dao.StoreInfo.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "si." + dao.StoreInfo.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "si." + dao.StoreInfo.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if !g.IsEmpty(in.Search) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	return req
}

// List 分页读取
func (s *sStoreFee) list(ctx context.Context, p *model.StoreFeeListInput) (out *model.StoreFeeListOutput, err error) {
	in := s.buildStoreFeeListQuery(ctx, p)
	query := dao.StoreInfo.Ctx(ctx).As("si").InnerJoin(dao.StoreBase.Table(), "sb", "si.store_id = sb.store_id")

	query = query.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.StoreFeeListOutput{
		Items: make([]*model.StoreFeeListVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}
	// 分页
	query = query.Fields("si.*").Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
func (s *sStoreFee) GetStoreFeeList(ctx context.Context, in *model.StoreFeeListInput) (*model.StoreFeeListOutput, error) {
	list, err := s.list(ctx, in)

	if err != nil {
		return nil, err
	}

	out := &model.StoreFeeListOutput{}
	if errScan := gconv.Scan(list, &out); errScan != nil {
		return nil, errScan
	}

	if len(out.Items) == 0 {
		return out, nil
	}

	if err := s.injectStoreFeeCfg(ctx, out); err != nil {
		return nil, err
	}

	if err := s.injectStoreFeeListStore(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}
func (s *sStoreFee) injectStoreFeeCfg(ctx context.Context, out *model.StoreFeeListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, uint(out.Items[i].StoreId))
	}

	fields, err := gstructs.TagMapField(out.Items[0], []string{"key"})
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(fields))
	for _, field := range fields {
		keys = append(keys, field.TagValue)
	}

	q := &do.StoreFeeListInput{
		Where: do.StoreFee{StoreId: storeIds, State: consts.FeeStatePass},
	}
	res, err := dao.StoreFee.Find(ctx, q)
	if err != nil {
		return err
	}
	mp := make(map[uint]map[string]bool, len(res))
	for _, v := range res {
		if _, ok := mp[v.StoreId]; !ok {
			mp[v.StoreId] = make(map[string]bool, 0)
		}
		mp[v.StoreId][v.SrvId] = true
	}

	for _, vo := range out.Items {
		if v, ok := mp[uint(vo.StoreId)]; ok {
			if _, ok1 := v[string(consts.FeeSrvIdPlatformFee)]; ok1 {
				vo.PlatformFeeEnable = true
			}
			if _, ok1 := v[string(consts.FeeSrvIdBaseSrvFee)]; ok1 {
				vo.BaseSrvFeeEnable = true
			}
			if _, ok1 := v[string(consts.FeeSrvIdDepositFee)]; ok1 {
				vo.DepositEnable = true
			}
		}
	}

	return nil
}

// injectStoreFeeListStore 获取店铺信息
func (s *sStoreFee) injectStoreFeeListStore(ctx context.Context, out *model.StoreFeeListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, uint(out.Items[i].StoreId))
	}

	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}

	for _, vo := range out.Items {
		if _, ok := storeBaseMap[uint(vo.StoreId)]; ok {
			vo.SellerStore = storeBaseMap[uint(vo.StoreId)]
		}
	}

	return nil
}
