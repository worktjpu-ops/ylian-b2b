package user

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"math/rand"
	"time"

	"github.com/gogf/gf/v2/text/gstr"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sUserSearchHistory struct{}

func init() {
	service.RegisterUserSearchHistory(NewUserSearchHistory())
}

func NewUserSearchHistory() *sUserSearchHistory {
	return &sUserSearchHistory{}
}
func (s *sUserSearchHistory) md5(in string) string {
	hasher := md5.New()
	// 将字符串转换为字节数组
	data := []byte(in)
	// 使用Write方法将字节数组写入哈希对象
	hasher.Write(data)
	// 计算哈希值
	return hex.EncodeToString(hasher.Sum(nil))
}

// Find 查询数据
func (s *sUserSearchHistory) Find(ctx context.Context, in *do.UserSearchHistoryListInput) (out []*entity.UserSearchHistory, err error) {
	out, err = dao.UserSearchHistory.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sUserSearchHistory) List(ctx context.Context, in *do.UserSearchHistoryListInput) (out *do.UserSearchHistoryListOutput, err error) {
	out, err = dao.UserSearchHistory.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sUserSearchHistory) Add(ctx context.Context, in *do.UserSearchHistory) (err error) {
	in.SearchId = s.md5(in.SearchKeyword.(string))
	res, errGet := dao.UserSearchHistory.Get(ctx, in.SearchId)
	if errGet != nil {
		return errGet
	}
	if res != nil {
		in.SearchNums = res.SearchNums + 1
	}

	_, err = dao.UserSearchHistory.Save(ctx, in)
	if err != nil {
		return err
	}
	return
}

// Edit 编辑
func (s *sUserSearchHistory) Edit(ctx context.Context, in *do.UserSearchHistory) (err error) {
	return s.Add(ctx, in)
}

// Remove 删除多条记录模式
func (s *sUserSearchHistory) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.UserSearchHistory.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetSearchInfo 返回搜索关键词
func (s *sUserSearchHistory) GetSearchInfo(ctx context.Context) (*pt.BuyerPtSearchHistoryRes, error) {
	infoRes := &pt.BuyerPtSearchHistoryRes{}

	suggestSearchWords := service.ConfigBase().GetStr(ctx, "suggest_search_words", "")
	searchHotWords := service.ConfigBase().GetStr(ctx, "search_hot_words", "")

	if suggestSearchWords != "" {
		wordsArray := gstr.Split(suggestSearchWords, ",")
		if len(wordsArray) > 0 {
			// 设置种子，以确保每次运行都能生成不同的随机数序列
			rand.Seed(time.Now().UnixNano())

			// 生成一个介于 0 和 len(wordsArray)-1 之间的随机索引
			randomIndex := rand.Intn(len(wordsArray))

			wordStr := wordsArray[randomIndex]
			searchWordVo := model.SearchWordVo{
				DefaultSearchLabel: wordStr,
				DefaultSearchWords: wordStr,
			}
			infoRes.SuggestSearchWords = searchWordVo
		}

		infoRes.SearchHotWords = gstr.Split(searchHotWords, ",")
	}

	infoRes.SearchHistoryWords = []string{}
	user := service.BizCtx().GetUser(ctx)

	if user != nil {
		// 查询用户搜索记录
		searchHistories, _ := dao.UserSearchHistory.Find(ctx, &do.UserSearchHistoryListInput{
			Where: do.UserSearchHistory{UserId: user.UserId},
			BaseList: ml.BaseList{
				Sidx: dao.UserSearchHistory.Columns().UpdatedAt,
				Sort: ml.ORDER_BY_DESC,
			},
		})

		if len(searchHistories) > 0 {
			keyWords := make([]string, len(searchHistories))
			for i, history := range searchHistories {
				keyWords[i] = history.SearchKeyword
			}
			infoRes.SearchHistoryWords = keyWords
		} else {
			infoRes.SearchHistoryWords = []string{}
		}
	}

	return infoRes, nil
}
