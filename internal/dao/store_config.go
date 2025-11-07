package dao

import (
	"context"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gstructs"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

// internalStoreConfigDao is internal type for wrapping internal DAO implements.
type internalStoreConfigDao = *internal.StoreConfigDao

// internalStoreConfigColumns is an internal type alias for wrapping the common functionality.
type internalStoreConfigWrapper = *global.CommonWrapper[*entity.StoreConfig]

// storeConfigDao is the data access object for table shop_store_config.
// You can define custom methods on it to extend its functionality as you wish.
type storeConfigDao struct {
	internalStoreConfigDao
	internalStoreConfigWrapper
}

var (
	storeConfig        = internal.NewStoreConfigDao()
	storeConfigWrapper = &global.CommonWrapper[*entity.StoreConfig]{IDBWrapper: storeConfig, Pri: storeConfig.Columns().Key}
	// StoreConfig is globally public accessible object for table shop_store_config operations.
	StoreConfig = storeConfigDao{
		storeConfig,
		storeConfigWrapper,
	}
)

// Fill with you ideas below.

func (dao *storeConfigDao) Add(ctx context.Context, data any) (lastInsertId int64, err error) {
	res, err := dao.Ctx(ctx).OmitNil().Insert(data)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (dao *storeConfigDao) Save(ctx context.Context, data any) (affected int64, err error) {
	res, err := dao.Ctx(ctx).OnConflict(storeConfig.Columns().Key, storeConfig.Columns().MyStoreId, storeConfig.Columns().CustomerStoreId).OmitNil().Save(data)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// GetValue 获取一个 key 的 value
func (dao *storeConfigDao) GetValue(ctx context.Context, key string, masterId, slaveId uint) (v *gvar.Var, err error) {
	one, err := dao.Filter(ctx, nil).Fields(dao.Columns().Value).One(&do.StoreConfig{
		Key:             key,
		MyStoreId:       masterId,
		CustomerStoreId: slaveId,
	})
	if err != nil {
		return nil, err
	}
	return one["value"], nil
}

// ScanToStruct 将数据库查询结果转换为结构体
// data 必须包含 key 的标签，否则转换会不成功
func (dao *storeConfigDao) ScanToStruct(ctx context.Context, builder func(m *gdb.Model) *gdb.Model, data any) (err error) {
	type KeyVal struct {
		Key   string `orm:"key"`
		Value string `orm:"value"`
	}
	var cfg []*KeyVal

	fields, err := gstructs.TagMapField(data, []string{"key"})
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(fields))
	for _, field := range fields {
		keys = append(keys, field.TagValue)
	}

	err = builder(dao.Ctx(ctx).WhereIn(dao.Columns().Key, keys)).Scan(&cfg)
	if err != nil {
		return err
	}
	if len(cfg) == 0 {
		return
	}
	tmp := make(map[string]any, len(cfg))
	for _, v := range cfg {
		if _, exist := tmp[v.Key]; exist {
			return gerror.Newf("key %s is duplicated", v.Key)
		}
		tmp[v.Key] = v.Value
	}
	return gconv.StructTag(tmp, data, "key")
}

// SaveFromStruct 将结构体保存到数据库
func (dao *storeConfigDao) SaveFromStruct(ctx context.Context, base *do.StoreConfig, value any) (affected int64, err error) {
	if base.MyStoreId == nil || base.CustomerStoreId == nil {
		return 0, gerror.New("MyStoreId and CustomerStoreId is required")
	}

	fields := gconv.Map(value, gconv.MapOption{Tags: []string{"key"}})
	data := make([]*do.StoreConfig, 0, len(fields))
	for key, val := range fields {
		if g.IsNil(val) {
			continue
		}
		d := &do.StoreConfig{}
		*d = *base
		d.Key = key
		d.Value = val
		data = append(data, d)
	}
	if len(data) == 0 {
		return 0, gerror.New("data is required")
	}
	return dao.Save(ctx, data)
}
