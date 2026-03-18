package dtoadmin

type CreateArticleDTO struct {
	ArticleCategory string `validate:"required,len=24"`        // 分类ID，Mongo ObjectID 24 位 hex
	ArticleTitle    string `validate:"required,min=1,max=128"` // 标题
	ArticleCover    string `validate:"required,url"`           // 封面图 OSS 地址
	ArticleContext  string `validate:"required"`               // 正文富文本
	ArticleStatus   int8   `validate:"required,oneof=0 1"`     // 0-草稿 1-已发布
}

type UpdateArticleDTO struct {
	ArticleId       string `validate:"required,len=24"`        // 文章ID，Mongo ObjectID 24 位 hex
	ArticleCategory string `validate:"required,len=24"`        // 分类ID，Mongo ObjectID 24 位 hex
	ArticleTitle    string `validate:"required,min=1,max=128"` // 标题
	ArticleCover    string `validate:"required,url"`           // 封面图 OSS 地址
	ArticleContext  string `validate:"required"`               // 正文富文本
	ArticleStatus   int8   `validate:"required,oneof=0 1"`     // 0-草稿 1-已发布
}
