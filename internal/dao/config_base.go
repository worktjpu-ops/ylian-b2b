package dao

import (
	"context"

	"github.com/gogf/gf/v2/container/gvar"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

// internalConfigBaseDao is internal type for wrapping internal DAO implements.
type internalConfigBaseDao = *internal.ConfigBaseDao

// internalConfigBaseWrapper is an internal type alias for wrapping the common functionality.
type internalConfigBaseWrapper = *global.CommonWrapper[*entity.ConfigBase]

// configBaseDao is the data access object for table sys_config_base.
// You can define custom methods on it to extend its functionality as you wish.
type configBaseDao struct {
	internalConfigBaseDao
	internalConfigBaseWrapper
}

var (
	configBase        = internal.NewConfigBaseDao()
	configBaseWrapper = &global.CommonWrapper[*entity.ConfigBase]{
		IDBWrapper: configBase,
		Pri:        configBase.Columns().ConfigKey,
	}
	// ConfigBase is globally public accessible object for table sys_config_base operations.
	ConfigBase = configBaseDao{
		configBase,
		configBaseWrapper,
	}
)

// GetValue 获取一个 key 的 value
func (dao *configBaseDao) GetValue(ctx context.Context, key string) (v *gvar.Var, err error) {
	one, err := dao.FindOne(ctx, nil, &do.ConfigBase{
		ConfigKey: key,
	})
	if err != nil {
		return nil, err
	}
	if one == nil {
		return nil, nil
	}
	return gvar.New(one.ConfigValue), nil
}
