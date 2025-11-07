package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalArticleCommentDao is internal type for wrapping internal DAO implements.
type internalArticleCommentDao = *internal.ArticleCommentDao

// articleCommentDao is the data access object for table cms_article_comment.
// You can define custom methods on it to extend its functionality as you wish.
type articleCommentDao struct {
	internalArticleCommentDao
}

var (
	// ArticleComment is globally public accessible object for table cms_article_comment operations.
	ArticleComment = articleCommentDao{
		internal.NewArticleCommentDao(),
	}
)

// Fill with you ideas below.
