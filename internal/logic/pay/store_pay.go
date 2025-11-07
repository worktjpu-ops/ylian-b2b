package pay

import (
	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sStorePay struct{}

func init() {
	service.RegisterStorePay(NewStorePay())
}

func NewStorePay() *sStorePay {
	return &sStorePay{}
}

// Get 读取信息
func (s *sStorePay) Get(ctx context.Context, id any) (out *entity.StorePay, err error) {
	var list []*entity.StorePay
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
func (s *sStorePay) Gets(ctx context.Context, id any) (list []*entity.StorePay, err error) {
	err = dao.StorePay.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sStorePay) Find(ctx context.Context, in *model.StorePayListInput) (out []*entity.StorePay, err error) {
	out, err = dao.StorePay.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sStorePay) List(ctx context.Context, in *model.StorePayListInput) (out *model.StorePayListOutput, err error) {
	out, err = dao.StorePay.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sStorePay) Add(ctx context.Context, in *do.StorePay) (lastInsertId int64, err error) {
	lastInsertId, err = dao.StorePay.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sStorePay) Edit(ctx context.Context, in *do.StorePay) (affected int64, err error) {
	_, err = dao.StorePay.Edit(ctx, in.StoreId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStorePay) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.StorePay.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetPayPasswd 获取支付密码
func (s *sStorePay) GetPayPasswd(ctx context.Context, userId uint) (*entity.StorePay, error) {
	storePay, err := dao.StorePay.Get(ctx, userId)
	if err != nil {
		return nil, err
	}
	if storePay == nil {
		return nil, nil
	}
	return storePay, nil
}

// ChangePayPassword 修改支付密码
func (s *sStorePay) ChangePayPassword(ctx context.Context, oldPayPassword, newPayPassword, payPassword string, storeId uint) (bool, error) {
	storePay, err := s.GetPayPasswd(ctx, storeId)
	if err != nil {
		return false, err
	}

	if storePay == nil {
		// 新建支付密码
		if g.IsEmpty(newPayPassword) || g.IsEmpty(payPassword) {
			return false, gerror.New("密码不能为空！")
		}
		if newPayPassword != payPassword {
			return false, gerror.New("两次输入密码不一致！")
		}

		userPaySalt := grand.S(10)
		encryptedPassword := gmd5.MustEncryptString(userPaySalt + gmd5.MustEncryptString(newPayPassword))

		pay := &do.StorePay{
			StoreId:       storeId,
			UserPayPasswd: encryptedPassword,
			UserPaySalt:   userPaySalt,
		}

		if _, err := dao.StorePay.Save(ctx, pay); err != nil {
			return false, gerror.New("添加支付密码失败！")
		}
		return true, nil
	}

	// 修改密码
	oldSalt := storePay.UserPaySalt
	oldEncryptedPassword := gmd5.MustEncryptString(oldSalt + gmd5.MustEncryptString(oldPayPassword))

	if storePay.UserPayPasswd != oldEncryptedPassword {
		return false, gerror.New("原支付密码不正确！")
	}

	newSalt := grand.S(10)
	newEncryptedPassword := gmd5.MustEncryptString(newSalt + gmd5.MustEncryptString(newPayPassword))

	if newEncryptedPassword == oldEncryptedPassword {
		return false, gerror.New("新密码不能与原密码相同！")
	}

	pay := &do.StorePay{
		UserPayPasswd: newEncryptedPassword,
		UserPaySalt:   newSalt,
	}
	if _, err := dao.StorePay.Edit(ctx, storeId, pay); err != nil {
		return false, gerror.New("修改支付密码失败！")
	}

	return true, nil
}

// AddPayPassword 设置支付密码
func (s *sStorePay) AddPayPassword(ctx context.Context, newPayPassword, payPassword string, storeId uint) error {
	// 新建支付密码
	if g.IsEmpty(newPayPassword) || g.IsEmpty(payPassword) {
		return gerror.NewCode(code.PayPwdCreateFail, "密码不能为空！")
	}
	if newPayPassword != payPassword {
		return gerror.NewCode(code.PayPwdCreateFail, "两次输入密码不一致！")
	}

	userPaySalt := grand.S(10)
	encryptedPassword := gmd5.MustEncryptString(userPaySalt + gmd5.MustEncryptString(newPayPassword))

	pay := &do.StorePay{
		StoreId:       storeId,
		UserPayPasswd: encryptedPassword,
		UserPaySalt:   userPaySalt,
	}

	if _, err := dao.StorePay.Save(ctx, pay); err != nil {
		g.Log().Error(ctx, err)
		return gerror.NewCode(code.PayPwdCreateFail)
	}
	return nil
}
