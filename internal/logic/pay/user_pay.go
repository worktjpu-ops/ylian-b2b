package pay

import (
	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sUserPay struct{}

func init() {
	service.RegisterUserPay(NewUserPay())
}

func NewUserPay() *sUserPay {
	return &sUserPay{}
}

// Get 读取信息
func (s *sUserPay) Get(ctx context.Context, id any) (out *entity.UserPay, err error) {
	var list []*entity.UserPay
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条信息
func (s *sUserPay) Gets(ctx context.Context, id any) (list []*entity.UserPay, err error) {
	err = dao.UserPay.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sUserPay) Find(ctx context.Context, in *do.UserPayListInput) (out []*entity.UserPay, err error) {
	out, err = dao.UserPay.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserPay) List(ctx context.Context, in *do.UserPayListInput) (out *do.UserPayListOutput, err error) {
	out, err = dao.UserPay.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserPay) Add(ctx context.Context, in *do.UserPay) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserPay.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserPay) Edit(ctx context.Context, in *do.UserPay) (affected int64, err error) {
	_, err = dao.UserPay.Edit(ctx, in.UserId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserPay) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.UserPay.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetPayPasswd 获取支付密码
func (s *sUserPay) GetPayPasswd(ctx context.Context, userId uint) (*entity.UserPay, error) {
	userPay, err := dao.UserPay.Get(ctx, userId)
	if err != nil {
		return nil, err
	}
	if userPay == nil {
		return nil, nil
	}
	return userPay, nil
}

// ChangePayPassword 修改支付密码
func (s *sUserPay) ChangePayPassword(ctx context.Context, oldPayPassword, newPayPassword, payPassword string, userId uint) (bool, error) {
	userPay, err := s.GetPayPasswd(ctx, userId)
	if err != nil {
		return false, err
	}

	if userPay == nil {
		// 新建支付密码
		if g.IsEmpty(newPayPassword) || g.IsEmpty(payPassword) {
			return false, gerror.New("密码不能为空！")
		}
		if newPayPassword != payPassword {
			return false, gerror.New("两次输入密码不一致！")
		}

		userPaySalt := grand.S(10)
		encryptedPassword := gmd5.MustEncryptString(userPaySalt + gmd5.MustEncryptString(newPayPassword))

		pay := &do.UserPay{
			UserId:        userId,
			UserPayPasswd: encryptedPassword,
			UserPaySalt:   userPaySalt,
		}

		if _, err := dao.UserPay.Save(ctx, pay); err != nil {
			return false, gerror.New("添加支付密码失败！")
		}
		return true, nil
	}

	// 修改密码
	oldSalt := userPay.UserPaySalt
	oldEncryptedPassword := gmd5.MustEncryptString(oldSalt + gmd5.MustEncryptString(oldPayPassword))

	if userPay.UserPayPasswd != oldEncryptedPassword {
		return false, gerror.New("原支付密码不正确！")
	}

	newSalt := grand.S(10)
	newEncryptedPassword := gmd5.MustEncryptString(newSalt + gmd5.MustEncryptString(newPayPassword))

	if newEncryptedPassword == oldEncryptedPassword {
		return false, gerror.New("新密码不能与原密码相同！")
	}

	pay := &do.UserPay{
		UserPayPasswd: newEncryptedPassword,
		UserPaySalt:   newSalt,
	}
	if _, err := dao.UserPay.Edit(ctx, userId, pay); err != nil {
		return false, gerror.New("修改支付密码失败！")
	}

	return true, nil
}
