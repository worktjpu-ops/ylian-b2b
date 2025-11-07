package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalArticleCategoryDao is internal type for wrapping internal DAO implements.
type internalArticleCategoryDao = *internal.ArticleCategoryDao

// articleCategoryDao is the data access object for table cms_article_category.
// You can define custom methods on it to extend its functionality as you wish.
type articleCategoryDao struct {
	internalArticleCategoryDao
}

var (
	// ArticleCategory is globally public accessible object for table cms_article_category operations.
	ArticleCategory = articleCategoryDao{
		internal.NewArticleCategoryDao(),
	}
)

// Fill with you ideas below.
