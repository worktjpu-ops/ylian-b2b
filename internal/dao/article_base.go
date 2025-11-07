package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalArticleBaseDao is internal type for wrapping internal DAO implements.
type internalArticleBaseDao = *internal.ArticleBaseDao

// articleBaseDao is the data access object for table cms_article_base.
// You can define custom methods on it to extend its functionality as you wish.
type articleBaseDao struct {
	internalArticleBaseDao
}

var (
	// ArticleBase is globally public accessible object for table cms_article_base operations.
	ArticleBase = articleBaseDao{
		internal.NewArticleBaseDao(),
	}
)

// Fill with you ideas below.
