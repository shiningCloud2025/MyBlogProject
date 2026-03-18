package dtouser

type CreateArticleCommentDTO struct {
	ArticleId      string `validate:"required,len=24"` // 文章ID，Mongo ObjectID 24 位 hex
	CommentUserId  int64  `validate:"required,gt=0"`   // 评论用户ID
	CommentContent string `validate:"required,min=1"`  // 评论内容
}

type UpdateArticleCommentDTO struct {
	ArticleId      string `validate:"required,len=24"`
	CommentId      string `validate:"required,len=24"` // 评论ID
	CommentUserId  int64  `validate:"required,gt=0"`
	CommentContent string `validate:"required,min=1"`
}
