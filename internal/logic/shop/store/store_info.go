package store

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/logic/sys/optlog"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreInfo struct{}

func init() {
	service.RegisterStoreInfo(NewStoreInfo())
}

func NewStoreInfo() *sStoreInfo {
	return &sStoreInfo{}
}

// Get 查询一条记录
func (s *sStoreInfo) Get(ctx context.Context, id any) (out *entity.StoreInfo, err error) {
	var entities []*entity.StoreInfo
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
func (s *sStoreInfo) Gets(ctx context.Context, id any) (list []*entity.StoreInfo, err error) {
	list, err = dao.StoreInfo.Gets(ctx, id)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStoreInfo) Find(ctx context.Context, in *do.StoreInfoListInput) (out []*entity.StoreInfo, err error) {
	out, err = dao.StoreInfo.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStoreInfo) List(ctx context.Context, in *do.StoreInfoListInput) (out *do.StoreInfoListOutput, err error) {
	out, err = dao.StoreInfo.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStoreInfo) Add(ctx context.Context, in *do.StoreInfo) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StoreInfo.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStoreInfo) Edit(ctx context.Context, in *do.StoreInfo) (affected int64, err error) {
	_, err = dao.StoreInfo.Edit(ctx, in.StoreId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStoreInfo) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.StoreInfo.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetStoreInfoVoMap 获取店铺基本信息Map
func (s *sStoreInfo) GetStoreInfoVoMap(ctx context.Context, storeIds []uint) (map[uint]*model.StoreInfoVo, error) {

	store, errStore := s.Find(ctx, &do.StoreInfoListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreBase.Columns().StoreId,
					Val:    array.ArrayUnique(storeIds),
					Symbol: ml.EQ,
				},
			},
		},
	})
	if errStore != nil {
		return nil, errStore
	}
	ret := make(map[uint]*model.StoreInfoVo, len(storeIds))
	for i := range store {
		vo := &model.StoreInfoVo{}
		if errScan := gconv.Scan(store[i], vo); errScan != nil {
			return nil, errScan
		}
		ret[store[i].StoreId] = vo
	}
	return ret, nil
}

// GetAuditState 获取审核状态
func (s *sStoreInfo) GetAuditState(ctx context.Context, id any) (model.StoreStateEnum, error) {
	e, err := s.Get(ctx, id)
	if err != nil {
		return 0, err
	}

	return model.StoreStateEnum(e.StoreStateId), nil
}

// GetCertState 获取认证状态
func (s *sStoreInfo) GetCertState(ctx context.Context, id any) (model.StoreCertEnum, error) {
	e, err := s.Get(ctx, id)
	if err != nil {
		return 0, err
	}

	return model.StoreCertEnum(e.StoreCertId), nil
}

// IsCertPassed 是否审核通过
func (s *sStoreInfo) IsCertPassed(ctx context.Context, id any) error {
	state, errState := s.GetCertState(ctx, id)
	if errState != nil {
		g.Log().Error(ctx, "GetAuditState err: ", state, errState)
		return errState
	}
	if state != consts.StoreCertCertPassed && state != consts.StoreCertWaitReCert {
		return gerror.NewCode(code.StoreNoAudit, "当前店铺暂未认证，请先认证")
	}
	return nil
}

// AuditState 审核状态
func (s *sStoreInfo) AuditState(ctx context.Context, in *model.StoreAuditInput) error {
	errTx := dao.StoreInfo.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		info, err := s.Get(ctx, in.StoreId)
		if err != nil {
			return err
		}
		store, errStore := service.StoreBase().Get(ctx, in.StoreId)
		if errStore != nil {
			return errStore
		}
		if info == nil || store == nil {
			return gerror.NewCode(code.StoreAuditFail, "店铺不存在")
		}
		if model.StoreStateEnum(info.StoreStateId) == in.State {
			return nil
		}
		if model.StoreStateEnum(info.StoreStateId) != consts.StoreStateWaitAudit {
			return gerror.NewCode(code.StoreAuditFail, "不能审核")
		}

		storeStateMsg := map[model.StoreStateEnum]string{
			consts.StoreStateNoAudit:     "待审核",
			consts.StoreStateWaitAudit:   "审核中",
			consts.StoreStateAuditFailed: "审核不通过",
			consts.StoreStateAuditPassed: "审核通过",
		}
		if _, ok := storeStateMsg[in.State]; !ok {
			return gerror.NewCode(code.StoreAuditFail, "审核状态错误")
		}

		storeCertId := model.StoreCertEnum(0)
		if in.State == consts.StoreStateAuditPassed {
			storeCertId = consts.StoreCertCertPassed
		} else {
			storeCertId = consts.StoreCertNoCert
		}
		data := &do.StoreInfo{
			StoreId:      in.StoreId,
			StoreStateId: in.State,
			StoreCertId:  storeCertId,
			AuditRemark:  in.AuditRemark,
		}
		optLog := optlog.InitOptLogFromCtx(ctx, consts.OptObjAdminAudit).WithObjStoreId(in.StoreId)
		optLog.WithObj(func() []*model.OptMsg {
			return []*model.OptMsg{
				{
					Field: dao.StoreInfo.Columns().StoreStateId,
					From:  info.StoreStateId,
					To:    in.State,
					Opt:   consts.OptUpdate,
					Msg:   storeStateMsg[in.State],
				},
			}
		})
		if errSuccess := optLog.Success(); errSuccess != nil {
			return errSuccess
		}
		if err := service.OptLog().OptLogAssocAuditToCert(ctx, in.StoreId); err != nil {
			return err
		}

		if _, err := s.Edit(ctx, data); err != nil {
			return err
		}
		// 重新入驻
		if model.StoreTypeEnum(store.StoreType) == consts.StoreTypeSeller {
			if model.StoreCertEnum(info.StoreCertId) == consts.StoreCertWaitReCert {
				// 审核没通过，回滚
				if in.State == consts.StoreStateAuditFailed {
					if err := service.StoreEntry().DoSellerReEntryAuditFailed(ctx, in.StoreId); err != nil {
						g.Log().Error(ctx, err)
						return gerror.NewCode(code.StoreAuditFail, "重新入驻审核失败，回滚失败")
					}
				}
				// 审核通过，清理
				if in.State == consts.StoreStateAuditPassed {
					if err := service.StoreEntry().DoSellerReEntryAuditPassed(ctx, in.StoreId); err != nil {
						g.Log().Error(ctx, err)
						return gerror.NewCode(code.StoreAuditFail, "重新入驻审核通过，清理失败")
					}
				}
			}
			if model.StoreCertEnum(info.StoreCertId) == consts.StoreCertWaitCert {
				if in.State == consts.StoreStateAuditPassed {
					// 初次认证通过，赠送pc试用
					if err := service.StoreFee().AddPcTrialRecord(ctx, in.StoreId); err != nil {
						return gerror.NewCode(code.StoreAuditFail, "入驻审核失败，添加试用报错")
					}
				}
			}
		}
		if model.StoreCertEnum(info.StoreCertId) == consts.StoreCertWaitCert {
			if in.State == consts.StoreStateAuditPassed {
				// 设置默认账号最大数量
				if err := service.StoreFee().SetDefaultAccountMax(ctx, in.StoreId); err != nil {
					return gerror.NewCode(code.StoreAuditFail, "入驻审核失败，设置默认账号最大数量失败")
				}
			}
		}
		// 通知用户审核状态
		if err := s.NotifyAuditStateToUser(ctx, in, store); err != nil {
			return err
		}

		return nil
	})
	return errTx
}

// NotifyAuditStateToUser 通知用户审核状态
func (s *sStoreInfo) NotifyAuditStateToUser(ctx context.Context, in *model.StoreAuditInput, store *entity.StoreBase) error {
	q := &model.OptLogListInput{
		Where: do.OptLog{
			ObjStoreId: in.StoreId,
			OptObj: []model.OptObjEnum{
				consts.OptObjSellerAddEntry,
				consts.OptObjSellerEditEntry,
			},
		},
	}
	if model.StoreTypeEnum(store.StoreType) != consts.StoreTypeSeller {
		q.Where.OptObj = []model.OptObjEnum{
			consts.OptObjBuyerCreate,
			consts.OptObjBuyerCert,
		}
	}
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.OptLog.Columns().CreatedAt,
	})
	q.Size = 1
	res, err := dao.OptLog.FindOne(ctx, &q.BaseList, q.Where)
	if err != nil {
		return err
	}
	if res == nil {
		g.Log().Errorf(ctx, "未找到入驻记录: %d", in.StoreId)
		return nil
	}
	user, errUserInfo := service.UserInfo().Get(ctx, res.OptUserId)
	if errUserInfo != nil {
		return errUserInfo
	}

	sms := model.SmsCertAuditInput{
		Phone:       user.UserMobile,
		CountryCode: user.UserIntl,
		AccountName: user.UserNickname,
		StoreName:   store.StoreName,
		StoreType:   model.StoreTypeEnum(store.StoreType),
		IsSuccess:   true,
	}
	if in.State == consts.StoreStateAuditFailed {
		sms.IsSuccess = false
	}
	if err := service.Sms().SendCertAudit(ctx, &sms); err != nil {
		g.Log().Error(ctx, err)
	}
	return nil
}
