package login

import (
	"context"
	"fmt"
	"yinglianai.com/internal/consts/prms"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/phone"
)

type sRegister struct{}

func init() {
	service.RegisterRegister(New())
}

func New() *sRegister {
	return &sRegister{}
}

// checkRegister 用户注册
func (s *sRegister) checkRegister(ctx context.Context, input *model.RegisterInput) error {
	if !phone.IsValidNumber(fmt.Sprintf("%s%s", input.CountryCode, input.Phone)) {
		return gerror.New("请输入正确的手机号！")
	}

	// 判断connect绑定操作
	bindConnect, errUserBindConnect := service.UserBindConnect().GetByBindId(ctx, input.Phone, input.UserType)
	if errUserBindConnect != nil {
		return errUserBindConnect
	}
	if bindConnect != nil {
		return gerror.NewCode(code.RegisterPhoneHasUsed)
	}
	dbUserBase, errUserBase := service.UserBase().GetByAccount(ctx, input.Phone, input.UserType)

	if errUserBase != nil {
		return errUserBase
	}
	if dbUserBase != nil {
		return gerror.NewCode(code.RegisterAccountHasExists)
	}
	return nil
}

// createGroupDefaultStore 集团注册时，默认创建同名店铺
func (s *sRegister) createGroupDefaultStore(ctx context.Context, userId, pStoreId uint, input model.StoreCreateInput, employeeIn *model.EmployeeAddInput) error {
	in := input
	if input.StoreType == consts.StoreTypeBuyerGroup {

		in.StoreType = consts.StoreTypeBuyer
	}
	in.StoreName = fmt.Sprintf("%s-门店1", input.StoreName)
	in.OwnerUserId = userId
	storeId, errStore := service.StoreBase().DoCreate(ctx, &in)
	if errStore != nil {
		return errStore
	}
	//新注册的，则回填注册集团ID。
	storeInfo := &do.StoreInfo{
		StoreId:        storeId,
		CreatorStoreId: storeId,
	}
	if _, errStoreInfoEdit := service.StoreInfo().Edit(ctx, storeInfo); errStoreInfoEdit != nil {
		return errStoreInfoEdit
	}
	// 集团人员创建店铺
	// 绑定店铺到集团
	_, errStoreCompany := service.StoreCompany().Add(ctx, &do.StoreCompany{
		CompanyStoreId: pStoreId,
		StoreGroupId:   0,
		StoreId:        storeId,
	})
	if errStoreCompany != nil {
		return errStoreCompany
	}

	role, err := service.StoreRole().GetByKey(ctx, storeId, prms.RoleKeyAdmin)
	if err != nil {
		return err
	}

	employeeIn.BindStore = append(employeeIn.BindStore, &model.EmployeeBind{
		UserId:      userId,
		BindRoleKey: []string{role.RoleKey},
		BindStoreId: storeId,
	})
	return nil
}

// StoreRegister 供应商注册
func (s *sRegister) StoreRegister(ctx context.Context, input *model.StoreRegisterInput) (userId uint, err error) {
	errTx := dao.UserBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		userId, _, err = s.DoStoreRegister(ctx, input)
		return err
	})
	if errTx != nil {
		return 0, errTx
	}
	return userId, err
}

// DoStoreRegister 供应商注册
func (s *sRegister) DoStoreRegister(ctx context.Context, input *model.StoreRegisterInput) (userId, storeId uint, err error) {
	oldStore, errGetByName := service.StoreBase().GetByName(ctx, input.StoreName, input.StoreType)
	if errGetByName != nil {
		return 0, 0, errGetByName
	}
	if oldStore != nil {
		return 0, 0, gerror.NewCode(code.StoreNameRepeat)
	}

	userId, err = s.DoRegister(ctx, &input.RegisterInput)
	if err != nil {
		return 0, 0, err
	}

	input.StoreCreateInput.CompanyPhone = input.Phone
	input.StoreCreateInput.CompanyIntl = input.CountryCode
	input.OwnerUserId = userId
	storeId, errStore := service.StoreBase().DoCreate(ctx, &input.StoreCreateInput)
	if errStore != nil {
		return 0, 0, errStore
	}
	// 新增店铺员工
	employeeIn := &model.EmployeeAddInput{
		UserId:      userId,
		UserType:    input.UserType,
		UserName:    input.Phone,
		Phone:       input.Phone,
		StoreId:     storeId,
		CountryCode: input.CountryCode,
		EmployeeNo:  "",
	}
	if err := s.DoBindUserToStore(ctx, employeeIn, &input.StoreCreateInput); err != nil {
		return 0, 0, err
	}
	//var role *entity.StoreRole
	//if input.StoreType == consts.StoreTypeBuyerGroup {
	//	// 创建集团时，默认创建同名店铺
	//	errStore2 := s.createGroupDefaultStore(ctx, userId, storeId, input.StoreCreateInput, employeeIn)
	//	if errStore2 != nil {
	//		return 0, 0, errStore2
	//	}
	//}
	//
	//// 集团角色
	//role, err = service.StoreRole().GetByKey(ctx, storeId, consts.RoleKeyAdmin)
	//if err != nil {
	//	return 0, 0, err
	//}
	//if input.StoreType == consts.StoreTypeBuyer {
	//	employeeIn.BindStore = append(employeeIn.BindStore, &model.EmployeeBind{
	//		UserId:      userId,
	//		BindRoleKey: []string{role.RoleKey},
	//		BindStoreId: storeId,
	//	})
	//} else {
	//	employeeIn.BindCompany = append(employeeIn.BindCompany, &model.EmployeeBind{
	//		UserId:      userId,
	//		BindRoleKey: []string{role.RoleKey},
	//		BindStoreId: storeId,
	//	})
	//}
	//
	//errAddEmployees := service.StoreEmployee().DoAddEmployee(ctx, employeeIn)
	//if errAddEmployees != nil {
	//	return 0, 0, errAddEmployees
	//}
	//
	//if input.UserType == consts.UserTypeBuyer {
	//	if errBindLogin := service.StoreShareCode().DoBindAccess(ctx, userId, storeId, "register"); errBindLogin != nil {
	//		g.Log().Errorf(ctx, "绑定注册失败:%+v", errBindLogin)
	//		return 0, 0, gerror.NewCode(code.ShareCodeBindFail)
	//	}
	//}

	return userId, storeId, err
}

// DoBindUserToStore 绑定用户到店铺
func (s *sRegister) DoBindUserToStore(ctx context.Context, employeeIn *model.EmployeeAddInput, in *model.StoreCreateInput) error {
	// 新增店铺员工
	if in.StoreType == consts.StoreTypeBuyerGroup {
		// 创建集团时，默认创建同名店铺
		errStore2 := s.createGroupDefaultStore(ctx, employeeIn.UserId, employeeIn.StoreId, *in, employeeIn)
		if errStore2 != nil {
			return errStore2
		}
	}

	// 集团角色
	role, errStoreRole := service.StoreRole().GetByKey(ctx, employeeIn.StoreId, prms.RoleKeyAdmin)
	if errStoreRole != nil {
		return errStoreRole
	}
	if in.StoreType == consts.StoreTypeBuyer {
		employeeIn.BindStore = append(employeeIn.BindStore, &model.EmployeeBind{
			UserId:      employeeIn.UserId,
			BindRoleKey: []string{role.RoleKey},
			BindStoreId: employeeIn.StoreId,
		})
	} else {
		employeeIn.BindCompany = append(employeeIn.BindCompany, &model.EmployeeBind{
			UserId:      employeeIn.UserId,
			BindRoleKey: []string{role.RoleKey},
			BindStoreId: employeeIn.StoreId,
		})
	}

	errAddEmployees := service.StoreEmployee().DoAddEmployee(ctx, employeeIn)
	if errAddEmployees != nil {
		return errAddEmployees
	}
	if employeeIn.UserType == consts.UserTypeBuyer {
		if errBindLogin := service.StoreShareCode().DoBindAccess(ctx, employeeIn.UserId, employeeIn.StoreId, "register"); errBindLogin != nil {
			g.Log().Errorf(ctx, "绑定注册失败:%+v", errBindLogin)
			return gerror.NewCode(code.ShareCodeBindFail)
		}
	}
	return nil
}

// DoRegister 用户注册
func (s *sRegister) DoRegister(ctx context.Context, input *model.RegisterInput) (userId uint, err error) {
	userId = 0
	if errCheck := s.checkRegister(ctx, input); errCheck != nil {
		return userId, errCheck
	}
	// 账号，手机，邮箱注册方式走校验
	userAccount := input.Phone
	userInfo := &do.UserInfo{
		UserAccount:  userAccount,
		UserNickname: userAccount,
		UserMobile:   input.Phone,
		UserIntl:     input.CountryCode,
		UserType:     input.UserType,
	}

	now := gtime.Now()
	userSalt := uuid.New().String()

	userBase := &do.UserBase{}
	userBase.UserAccount = userAccount
	userBase.UserType = input.UserType
	if input.Password != "" {
		userBase.UserPassword, _ = gmd5.Encrypt(input.Password + userSalt)
		userBase.UserSalt = userSalt
	}

	// 用户基础表添加
	id, errUserBase := dao.UserBase.Add(ctx, userBase)
	if errUserBase != nil {
		return userId, errUserBase
	}
	userId = gconv.Uint(id)
	userBase.UserId = userId

	clientIp := "0.0.0.0"
	if req := g.RequestFromCtx(ctx); req != nil {
		clientIp = req.GetClientIp()
	}
	userLogin := &do.UserLogin{
		UserId:            userBase.UserId,
		UserRegDate:       now,
		UserRegTime:       now.UnixMilli(),
		UserRegIp:         clientIp,
		UserLastloginTime: now.UnixMilli(),
		UserLastloginIp:   clientIp,
	}
	if _, errUserLogin := dao.UserLogin.Save(ctx, userLogin); errUserLogin != nil {
		return userId, errUserLogin
	}

	userInfo.UserId = userId
	userInfo.UserGender = consts.UserGenderUnknown
	userInfo.UserBirthday = gtime.NewFromStr("1971-01-01")
	userInfo.UserLevelId = consts.UserLevelId
	userInfo.UserState = consts.UserStateActivation
	if _, errUserInfo := dao.UserInfo.Save(ctx, userInfo); errUserInfo != nil {
		return userId, errUserInfo
	}

	// 是否为手机号注册
	// connect绑定操作
	bindConnect := &do.UserBindConnect{}
	bindConnect.BindId = userAccount
	bindConnect.BindType = consts.MOBILE
	bindConnect.UserId = userId
	bindConnect.BindOpenid = userAccount
	bindConnect.BindActive = true
	bindConnect.UserType = input.UserType

	if _, errUserBindConnect := service.UserBindConnect().Add(ctx, bindConnect); errUserBindConnect != nil {
		return userId, errUserBindConnect
	}

	// User_Resource初始化
	if errInitUserPoints := service.UserResource().InitUserPoints(ctx, userId); errInitUserPoints != nil {
		return userId, errInitUserPoints
	}

	// 初始化用户经验表
	if errInitUserExperience := service.UserResource().InitUserExperience(ctx, userId); errInitUserExperience != nil {
		return userId, errInitUserExperience
	}

	// 判断传递的活动id
	//sourceUserId := s.GetSourceUserId(ctx)
	//if sourceUserId != 0 {
	//	input.UserParentId = sourceUserId
	//}
	//
	//// 分销用户来源 - 平台推广员功能，佣金平台出
	//// 修改用户上级关系
	//userParentId := input.UserParentId
	//
	//if userParentId != 0 {
	//	UserBase, err := dao.UserBase.Get(ctx, userParentId)
	//	if err != nil {
	//		return err
	//	}
	//	if UserBase != nil {
	//		// s.AddSourceUserId(ctx, userId, userParentId, input.ActivityId, input.SourceUccCode)
	//	}
	//
	//	// 分享券活动id
	//}
	//
	////记录渠道来源
	//sourceUccCode := s.GetSourceUccCode(ctx)
	//if sourceUccCode != "" {
	//	//s.AddChannelSourceUserId(ctx, userBase.UserId, sourceUccCode)
	//}

	return userId, err
}
