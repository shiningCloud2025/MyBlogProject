package dtouser

type CreateCommentDTO struct {
	CommentUserId  int64  `validate:"required,gt=0"`  // 评论用户ID
	CommentContent string `validate:"required,min=1"` // 评论内容
}

type UpdateCommentDTO struct {
	CommentId      string `validate:"required,len=24"` // 评论ID，Mongo ObjectID 24 位 hex
	CommentUserId  int64  `validate:"required,gt=0"`   // 评论用户ID（只能本人）
	CommentContent string `validate:"required,min=1"`  // 新内容
}

type CreateCommentReplyDTO struct {
	CommentId    string `validate:"required,len=24"` // 所属评论I D
	ReplyUserId  int64  `validate:"required,gt=0"`   // 回复用户ID
	ReplyContent string `validate:"required,min=1"`  // 回复内容
}

type UpdateCommentReplyDTO struct {
	CommentId    string `validate:"required,len=24"` // 所属评论ID
	ReplyId      string `validate:"required,len=24"` // 回复ID
	ReplyUserId  int64  `validate:"required,gt=0"`   // 回复用户ID（只能本人）
	ReplyContent string `validate:"required,min=1"`  // 新内容
}
