package login

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility"
	"yinglianai.com/utility/code"
)

type sLogin struct{}

func init() {
	service.RegisterLogin(New())
}

func New() *sLogin {
	return &sLogin{}
}

// Login 用户登录
func (s *sLogin) Login(ctx context.Context, user *entity.UserBase) (out model.LoginOutput, err error) {
	// 获取用户信息
	userInfo, err := dao.UserInfo.Get(ctx, user.UserId)
	if err != nil {
		return out, gerror.NewCode(code.LoginFail)
	}

	// 判断当前用户状态
	if userInfo.UserState != consts.UserStateActivation {
		return out, gerror.NewCode(code.LoginStateLock)
	}
	clientRoleId := s.getClientRoleId(ctx)
	u := &model.ContextUser{
		UserId:       user.UserId,
		UserAccount:  user.UserAccount,
		UserNickname: userInfo.UserNickname,
		UserSalt:     user.UserSalt,
		UserType:     user.UserType,
		//RoleId:       roleIds,
		//StoreId:      store.StoreId,
		//StoreType:    model.StoreTypeEnum(store.StoreType),
		StoreGroupId: 0,
		ClientId:     clientRoleId,
	}
	// 查询该账号所有绑定
	userRole, errUserRoleCompany := service.UserRoleCompany().Find(ctx, &do.UserRoleCompanyListInput{
		Where: do.UserRoleCompany{UserId: user.UserId},
	})
	if errUserRoleCompany != nil {
		g.Log().Error(ctx, "角色失败", errUserRoleCompany, userRole)
		return out, gerror.NewCode(code.LoginFail)
	}
	// 未入驻的账号
	if len(userRole) > 0 {
		roleMp := make(map[uint][]*entity.UserRoleCompany, len(userRole))
		storeIds := make([]uint, 0)
		for _, v := range userRole {
			storeIds = append(storeIds, v.StoreId)
			roleMp[v.StoreId] = append(roleMp[v.StoreId], v)
		}

		// 获取默认登录店铺
		store := &entity.StoreBase{}
		defaultStore, errStore := service.StoreBase().GetDefaultLoginStore(ctx, storeIds)
		if errStore != nil {
			g.Log().Error(ctx, "角色失败", errStore, store)
			return out, gerror.NewCode(code.LoginFail)
		}
		if defaultStore.StoreId != consts.AdminPlatformStoreId && !defaultStore.StoreIsOpen {
			return out, gerror.NewCode(code.LoginDisableStoreFailed)
		}
		store = defaultStore

		roleIds := make([]int64, 0)
		for _, v := range roleMp[store.StoreId] {
			roleIds = append(roleIds, v.RoleId)
		}
		if len(roleIds) == 0 {
			return out, gerror.NewCode(code.LoginFail)
		}
		u.RoleId = roleIds
		u.StoreId = store.StoreId
		u.StoreType = model.StoreTypeEnum(store.StoreType)

		if model.UserTypeEnum(user.UserType) == consts.UserTypeBuyer && u.StoreId != 0 {
			if errBindLogin := service.StoreShareCode().BindAccess(ctx, user.UserId, u.StoreId, "login"); errBindLogin != nil {
				return out, errBindLogin
			}
		}
	}
	if v := ctx.Value(consts.ContextWechatOpenId); v != nil {
		u.OpenId = v.(string)
	}
	if v := ctx.Value(consts.ContextWechatSessionKey); v != nil {
		u.SessionKey = v.(string)
	}
	token, errToken := s.getToken(ctx, u)
	if errToken != nil {
		glog.Warning(ctx, "gen token error", errToken)
		return out, gerror.NewCode(code.LoginFail)
	}

	out.Token = *token
	out.UserId = user.UserId

	return out, nil
}

func (s *sLogin) getClientRoleId(ctx context.Context) uint {
	clientId := g.RequestFromCtx(ctx).GetHeader("client-id")
	roleId := gconv.Uint(clientId)
	if roleId < consts.RoleUser || roleId > consts.RolePlatformAdmin {
		roleId = consts.RoleUser
	}
	return roleId
}

func (s *sLogin) getToken(ctx context.Context, user *model.ContextUser) (*model.Token, error) {
	accessToken, err := utility.GenerateAccessToken(ctx, user)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utility.GenerateRefreshToken(ctx, user)
	if err != nil {
		return nil, err
	}

	return &model.Token{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		RefreshToken: refreshToken,
		ExpiresIn:    utility.GetAccessTokenTtl(ctx),
	}, nil
}

// LoginById 用户登录
func (s *sLogin) LoginById(ctx context.Context, userId uint) (out model.LoginOutput, err error) {
	// 获取用户信息
	user, errGet := service.UserBase().Get(ctx, userId)

	if errGet != nil || user == nil {
		return out, gerror.NewCode(code.LoginFail)
	}

	return s.Login(ctx, user)
}

func (s *sLogin) LoginByWechat(ctx context.Context, in *model.LoginByWechatInput) (out model.LoginOutput, err error) {
	login, err := service.MiniProgram().Login(ctx, in.Code)
	if err != nil {
		g.Log().Warningf(ctx, "mini program login err: %s", err.Error())
		return model.LoginOutput{}, gerror.NewCode(code.LoginFail)
	}
	ctx = context.WithValue(context.WithValue(ctx, consts.ContextWechatOpenId, login.OpenID), consts.ContextWechatSessionKey, login.SessionKey)
	bind, err := dao.UserBindConnect.FindOne(ctx, nil, &do.UserBindConnect{BindOpenid: login.OpenID, UserType: in.UserType, BindActive: true})
	if err != nil {
		return model.LoginOutput{}, err
	}
	if bind == nil {
		return model.LoginOutput{}, gerror.New("请检查账户是否绑定微信登录")
	}
	// 获取用户信息
	user, errGet := service.UserBase().Get(ctx, bind.UserId)
	if errGet != nil || user == nil {
		return out, gerror.NewCode(code.LoginFail)
	}
	return s.Login(ctx, user)
}

func (s *sLogin) DoLoginByPwd(ctx context.Context, in *model.LoginInput) (out model.LoginOutput, err error) {
	// 获取用户信息
	user, errGetByAccount := service.UserBase().GetByAccount(ctx, in.UserAccount, in.UserType)

	if errGetByAccount != nil || user == nil {
		return out, gerror.NewCode(code.LoginPwdFailed)
	}

	// 密码校验
	pwd, _ := gmd5.Encrypt(in.Password + user.UserSalt)

	if user.UserPassword != pwd {
		return out, gerror.NewCode(code.LoginPwdFailed)
	}

	return s.Login(ctx, user)
}

func (s *sLogin) DoLoginBySms(ctx context.Context, in *model.LoginSmsInput) (out model.LoginOutput, err error) {
	// 获取用户信息
	user, errGetByAccount := service.UserBase().GetByAccount(ctx, in.UserAccount, in.UserType)

	if errGetByAccount != nil || user == nil {
		return out, gerror.NewCode(code.LoginSmsFailed)
	}

	return s.Login(ctx, user)
}

// DoLoginRegisterBySms 登录注册
func (s *sLogin) DoLoginRegisterBySms(ctx context.Context, in *model.LoginSmsInput) (out model.LoginOutput, err error) {
	// 获取用户信息
	user, errGetByAccount := service.UserBase().GetByAccount(ctx, in.UserAccount, in.UserType)

	if errGetByAccount != nil {
		return out, gerror.NewCode(code.LoginSmsFailed)
	}
	if user == nil {
		pwd := grand.Letters(4) + grand.Digits(4)
		r := &model.RegisterInput{
			Phone:       in.UserAccount,
			Sms:         "",
			CountryCode: in.CountryCode,
			Password:    pwd,
			UserType:    in.UserType,
		}
		_, errReg := service.Register().DoRegister(ctx, r)
		if errReg != nil {
			return out, gerror.NewCode(code.RegisterFail)
		}
		user, errGetByAccount = service.UserBase().GetByAccount(ctx, in.UserAccount, in.UserType)
		if errGetByAccount != nil {
			return out, gerror.NewCode(code.LoginSmsFailed)
		}
		err = service.Sms().SendPwd(ctx, &model.SmsPwdInput{
			Phone:       r.Phone,
			CountryCode: in.CountryCode,
			AccountName: r.Phone,
			Pwd:         r.Password,
		})
		if err != nil {
			g.Log().Error(ctx, err)
		}
	}

	return s.Login(ctx, user)
}

// DoResetPasswd 修改密码
//
// @param userId   用户编号
// @param password 用户密码
// @return
func (s *sLogin) DoResetPasswd(ctx context.Context, userId uint, password string) (bool, error) {
	// 重置密码
	userSalt := guid.S()
	encodePassword := s.EncodePassword(ctx, password, userSalt)

	userBase := &do.UserBase{
		UserId:       userId,
		UserPassword: encodePassword,
		UserSalt:     userSalt,
	}

	_, err := dao.UserBase.Edit(ctx, userId, userBase)
	if err != nil {
		return false, gerror.New("修改密码失败")
	}

	return true, nil
}

// EncodePassword 加密密码
func (s *sLogin) EncodePassword(_ context.Context, password, userSalt string) string {
	pwd, _ := gmd5.Encrypt(password + userSalt)
	return pwd
}

func (s *sLogin) Logout(ctx context.Context) error {
	return nil
}

// AddSourceUserId 添加分销来源用户 - 台推广员功能，佣金平台出
func (s *sLogin) AddSourceUserId(ctx context.Context, userId, userParentId, activityId uint, sourceUccCode string) bool {
	// 分销用户来源 - 平台推广员功能，佣金平台出
	if userParentId != 0 {
		// 初始化推广员记录
		userActive := service.ConfigBase().GetBool(ctx, "distribution_user_auto_active", false)
		service.UserDistribution().InitDistributionUser(ctx, userParentId, userActive)

		// 查找合伙人
		userParentRow, _ := dao.UserDistribution.Get(ctx, userParentId)
		rootUserId := uint(0)
		if userParentRow != nil && userParentRow.UserParentId != 0 {
			rootUserId = userParentRow.UserParentId
		}

		userDistribution := &do.UserDistribution{
			UserId:        userId,
			UserParentId:  userParentId,
			UserPartnerId: rootUserId,
			UserTime:      uint64(time.Now().UnixMilli()),
			ActivityId:    activityId,
		}

		// 新注册用户
		fxUserRow, _ := dao.UserDistribution.Get(ctx, userId)
		if fxUserRow == nil {
			// 添加用户关系
			if !service.UserDistribution().AddPlantformUser(ctx, userDistribution) {
				panic("添加用户关系失败")
				return false
			}

			// 带来粉丝，赠送积分
			// 赠送积分
			plantformFxGiftPoint := service.ConfigBase().GetFloat(ctx, "plantform_fx_gift_point", 0)
			if plantformFxGiftPoint > 0 {
				desc := fmt.Sprintf("推广粉丝 %d 送积分 %.2f", userId, plantformFxGiftPoint)

				userPointsVo := &model.UserPointsVo{
					UserId:        userParentId,
					Points:        plantformFxGiftPoint,
					PointsTypeId:  consts.POINTS_TYPE_FX_FANS,
					PointsLogDesc: desc,
				}

				if _, err := service.UserResource().Points(ctx, userPointsVo); err != nil {
					panic("积分操作失败")
					return false
				}
			}
		}
	}

	return true
}

// GetSourceUserId 用户来源
func (s *sLogin) GetSourceUserId(ctx context.Context) uint {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return 0
	}
	sourceUserId := gconv.Uint(request.Get("source_user_id"))

	if sourceUserId == 0 {
		sourceUserId = gconv.Uint(request.Get("user_parent_id"))
	}

	return sourceUserId
}

// GetSourceUccCode 获取用户 UCC Code
func (s *sLogin) GetSourceUccCode(ctx context.Context) string {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return ""
	}
	return gconv.String(request.Get("source_ucc_code"))
}

// SetUserFromJwt 从 jwt 设置用户信息
func SetUserFromJwt(ctx context.Context, claim *utility.BizUserClaims) {
	// todo claim.UserSalt读取用户信息，查看UserSalt是否变更，变更则失效
	// todo 细化判断服务角色
	requestURI := g.RequestFromCtx(ctx).RequestURI
	clientId := uint(0)
	if strings.HasPrefix(requestURI, "/manage") {
		clientId = 1
	} else {
		if strings.HasPrefix(requestURI, "/front/account/user/info") {
			clientId = 1
		}
	}

	// todo 读取其它信息，存入
	service.BizCtx().SetUser(ctx, &model.ContextUser{
		UserId:       claim.UserId,
		UserAccount:  claim.UserAccount,
		UserNickname: claim.UserNickname,
		UserSalt:     claim.UserSalt,
		UserType:     claim.UserType,
		RoleId:       claim.RoleId,
		StoreId:      claim.StoreId,
		StoreType:    claim.StoreType,
		ClientId:     clientId,
	})

}
