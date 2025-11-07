package user

import (
	"context"
	"fmt"
	"sync"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

var (
	userLevelMapMu sync.RWMutex
)

type sUserLevel struct{}

func init() {
	service.RegisterUserLevel(NewUserLevel())
}

func NewUserLevel() *sUserLevel {
	return &sUserLevel{}
}

// Find 查询数据
func (s *sUserLevel) Find(ctx context.Context, in *do.UserLevelListInput) (out []*entity.UserLevel, err error) {
	out, err = dao.UserLevel.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserLevel) List(ctx context.Context, in *do.UserLevelListInput) (out *do.UserLevelListOutput, err error) {
	out, err = dao.UserLevel.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserLevel) Add(ctx context.Context, in *do.UserLevel) (lastInsertId int64, err error) {
	lastInsertId, err = dao.UserLevel.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sUserLevel) Edit(ctx context.Context, in *do.UserLevel) (affected int64, err error) {
	_, err = dao.UserLevel.Edit(ctx, in.UserLevelId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sUserLevel) Remove(ctx context.Context, id any) (affected int64, err error) {
	//是否内置
	one, err := dao.UserLevel.Get(ctx, id)
	if one.UserLevelIsBuildin {
		return 0, gerror.New("系统内置，不可删除")
	}

	//是否有子项
	count, err := dao.UserInfo.Ctx(ctx).Count(do.UserInfo{UserLevelId: id})

	if err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, gerror.New(fmt.Sprintf("有 %d 条记录使用，不可删除", count))
	}

	affected, err = dao.UserLevel.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sUserLevel) initUserLevelData(ctx context.Context) {
	userLevels, _ := dao.UserLevel.Find(ctx, &do.UserLevelListInput{})

	//userLevelMapMu.Lock() // 加写锁
	//defer userLevelMapMu.Unlock()

	global.UserLevelMap = make(map[uint]string)
	global.UserLevelRateMap = make(map[uint]float64)

	for _, userLevel := range userLevels {
		global.UserLevelMap[userLevel.UserLevelId] = userLevel.UserLevelName
		global.UserLevelRateMap[userLevel.UserLevelId] = float64(userLevel.UserLevelRate)
	}
}

func (s *sUserLevel) GetUserLevelRateMap(ctx context.Context) map[uint]float64 {
	userLevelMapMu.RLock() // 加读锁
	defer userLevelMapMu.RUnlock()

	if len(global.UserLevelRateMap) == 0 {
		s.initUserLevelData(ctx)
	}

	return global.UserLevelRateMap
}
