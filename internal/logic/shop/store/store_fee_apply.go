package store

import (
	"context"
	"errors"
	"reflect"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

const (
	DefaultAccountMax = 5
	AccountMax        = 10
)

type sStoreFeeApply struct{}

func init() {
	service.RegisterStoreFeeApply(NewStoreFeeApply())
}

func NewStoreFeeApply() *sStoreFeeApply {
	return &sStoreFeeApply{}
}

// Get 查询一条记录
func (s *sStoreFeeApply) Get(ctx context.Context, id any) (out *entity.StoreFeeApply, err error) {
	var entities []*entity.StoreFeeApply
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
func (s *sStoreFeeApply) Gets(ctx context.Context, id any) (list []*entity.StoreFeeApply, err error) {
	list, err = dao.StoreFeeApply.Gets(ctx, id)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// Find 查询数据
func (s *sStoreFeeApply) Find(ctx context.Context, in *do.StoreFeeApplyListInput) (out []*entity.StoreFeeApply, err error) {
	out, err = dao.StoreFeeApply.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreFeeApply) List(ctx context.Context, in *do.StoreFeeApplyListInput) (out *do.StoreFeeApplyListOutput, err error) {
	out, err = dao.StoreFeeApply.List(ctx, in)

	return out, err
}

// Remove 删除多条记录模式
func (s *sStoreFeeApply) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreFeeApply.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sStoreFeeApply) checkApplyParams(ctx context.Context, in *model.FeeApplyAddInput) error {
	//if !in.Cfg.SoftwareEnable && !in.Cfg.StorageFeeEnable && !in.Cfg.TransactionSrvEnable && !in.Cfg.PaymentFeeEnable {
	//	return errors.New("至少选择一个服务")
	//}
	return nil
}

// Apply 申请费用订阅
func (s *sStoreFeeApply) Apply(ctx context.Context, in *model.FeeApplyAddInput) (string, error) {
	if err := s.checkApplyParams(ctx, in); err != nil {
		return "", err
	}
	applyId := ""
	errTx := dao.StoreFeeApply.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		n, errCount := dao.StoreFeeApply.Count(ctx, &do.StoreFeeApplyListInput{Where: do.StoreFeeApply{StoreId: in.StoreId, State: consts.FeeApplyStateWait}})
		if errCount != nil {
			return errCount
		}
		if n > 0 {
			return gerror.New("当前供应商有申请未处理，请耐心等待")
		}

		//helper := func(cfg *model.StoreConfigFeeOutput) {
		//	// 获取两个对象的反射值
		//	at := reflect.TypeOf(cfg).Elem()
		//	av := reflect.ValueOf(cfg).Elem()
		//	for i := 0; i < at.NumField(); i++ {
		//		if at.Field(i).Type.Kind() == reflect.Ptr && at.Field(i).Type == reflect.TypeOf(gtime.Now()) {
		//			if !av.Field(i).IsNil() && g.IsEmpty(av.Field(i).Interface()) {
		//				av.Field(i).Set(reflect.Zero(av.Field(i).Type()))
		//			}
		//		}
		//	}
		//}
		//helper(in.Cfg)

		//var cfg model.StoreConfigFeeOutput
		//if err := gconv.Scan(in.Cfg, &cfg); err != nil {
		//	return err
		//}
		no := service.NumberSeq().GenSeqNo(ctx, consts.SeqFeeApply)
		data := &do.StoreFeeApply{
			ApplyId:   no,
			StoreId:   in.StoreId,
			AdminId:   in.AdminId,
			ApplyFrom: in.ApplyFrom,
			State:     consts.FeeApplyStateWait,
			//Cfg:       gconv.String(cfg),
			SalePrice: 0,
			PayAmount: 0,
			ApplyAt:   gtime.Now(),
		}
		if _, err := dao.StoreFeeApply.Save(ctx, data); err != nil {
			return err
		}
		applyId = no
		return nil
	})
	return applyId, errTx
}

// AuditApply 审核费用订阅申请
func (s *sStoreFeeApply) AuditApply(ctx context.Context, applyId string, state model.FeeApplyStateEnum) error {
	errTx := dao.StoreFeeApply.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		e, errGet := s.Get(ctx, applyId)
		if errGet != nil {
			return errGet
		}
		if model.FeeApplyStateEnum(e.State) != consts.FeeApplyStateWait {
			return errors.New("该申请已审核")
		}
		// 审核通过
		_, errEdit := dao.StoreFeeApply.Edit(ctx, applyId, &do.StoreFeeApply{
			State:   state,
			AuditAt: gtime.Now(),
		})
		if errEdit != nil {
			return errEdit
		}
		if state == consts.FeeApplyStatePass {
			// 更新store_config
			if err := s.SaveFeeConfig(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
	return errTx
}

// SaveFeeConfig 保存费用配置
func (s *sStoreFeeApply) SaveFeeConfig(ctx context.Context, in *entity.StoreFeeApply) error {
	if g.IsEmpty(in.Cfg) {
		return nil
	}
	cfg := model.FeeSrv{}
	if err := gconv.Scan(in.Cfg, &cfg); err != nil {
		return err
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
	data := helper(cfg)
	if _, err := dao.StoreConfig.Save(ctx, data); err != nil {
		return nil
	}
	return nil
}

// GetApplyDetail 获取费用订阅申请详情
func (s *sStoreFeeApply) GetApplyDetail(ctx context.Context, applyId string) (*model.FeeApplyDetail, error) {
	res, err := s.Get(ctx, applyId)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	out := &model.FeeApplyDetail{
		StoreFeeApply: *res,
	}

	return out, nil
}
func (s *sStoreFeeApply) buildApplyListQuery(ctx context.Context, in *model.FeeApplyListInput) *do.StoreFeeApplyListInput {
	req := &do.StoreFeeApplyListInput{
		BaseList: in.BaseList,
	}
	req.WhereExt = append(req.WhereExt, &ml.WhereExt{
		Column: dao.StoreFeeApply.Columns().StoreId,
		Val:    in.StoreId,
		Symbol: ml.EQ,
	})
	if len(in.State) > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFeeApply.Columns().State,
			Val:    in.State,
			Symbol: ml.IN,
		})
	}
	if len(in.ApplyFrom) > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFeeApply.Columns().ApplyFrom,
			Val:    in.ApplyFrom,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFeeApply.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.StoreFeeApply.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	return req
}

// GetApplyList 获取费用订阅申请列表
func (s *sStoreFeeApply) GetApplyList(ctx context.Context, in *model.FeeApplyListInput) (*model.FeeApplyListOutput, error) {
	q := s.buildApplyListQuery(ctx, in)

	list, err := dao.StoreFeeApply.List(ctx, q)
	if err != nil {
		return nil, err
	}

	out := &model.FeeApplyListOutput{}
	if errScan := gconv.Scan(list, &out); errScan != nil {
		return nil, errScan
	}

	if len(out.Items) == 0 {
		return out, nil
	}

	if err := s.injectListStore(ctx, out); err != nil {
		return nil, err
	}
	if err := s.injectListUserName(ctx, out); err != nil {
		return nil, err
	}
	for _, vo := range out.Items {
		if !g.IsEmpty(vo.Cfg) {
			//if err := gconv.Scan(vo.Cfg, &vo.CfgVo); err != nil {
			//	return nil, err
			//}
			//vo.Cfg = ""
		}
	}
	return out, nil
}

// injectListStore 获取店铺信息
func (s *sStoreFeeApply) injectListStore(ctx context.Context, out *model.FeeApplyListOutput) error {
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

// injectListStore 获取店铺信息
func (s *sStoreFeeApply) injectListUserName(ctx context.Context, out *model.FeeApplyListOutput) error {
	userIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		userIds = append(userIds, out.Items[i].AdminId)
	}

	mp, errUserInfo := service.UserInfo().GetUserInfoMap(ctx, userIds)
	if errUserInfo != nil {
		return errUserInfo
	}

	for _, vo := range out.Items {
		if _, ok := mp[vo.AdminId]; ok {
			vo.AdminNickname = mp[vo.AdminId].UserNickname
		}
	}

	return nil
}
