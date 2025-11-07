package dao

import (
	"context"

	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalUserBindConnectDao is internal type for wrapping internal DAO implements.
type internalUserBindConnectDao = *internal.UserBindConnectDao

// internalUserBindConnectWrapper is an internal type alias for wrapping the common functionality.
type internalUserBindConnectWrapper = *global.CommonWrapper[*entity.UserBindConnect]

// userBindConnectDao is the data access object for table account_user_bind_connect.
// You can define custom methods on it to extend its functionality as you wish.
type userBindConnectDao struct {
	internalUserBindConnectDao
	internalUserBindConnectWrapper
}

var (
	userBindConnect        = internal.NewUserBindConnectDao()
	userBindConnectWrapper = &global.CommonWrapper[*entity.UserBindConnect]{
		IDBWrapper: userBindConnect,
		Pri:        userBindConnect.Columns().BindId,
	}
	// UserBindConnect is globally public accessible object for table account_user_bind_connect operations.
	UserBindConnect = userBindConnectDao{
		userBindConnect,
		userBindConnectWrapper,
	}
)

// Add 新增一条或多条记录
func (dao *userBindConnectDao) Add(ctx context.Context, data any) (lastInsertId int64, err error) {
	_, err = dao.Ctx(ctx).OmitNil().Insert(data)
	return 0, err
}

// Save 保存一条或多条数据
func (dao *userBindConnectDao) Save(ctx context.Context, data any) (affected int64, err error) {
	res, err := dao.Ctx(ctx).OmitNil().OnConflict(dao.Columns().BindId, dao.Columns().UserId).Save(data)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
