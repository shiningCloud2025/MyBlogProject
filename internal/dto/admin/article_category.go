package dtoadmin

type CreateArticleCategoryDTO struct {
	ArticleCategoryName      string `validate:"required,max=20"` // 分类名称
	ArticleCategoryIntroduce string `validate:"required"`        // 分类介绍
}

type UpdateArticleCategoryDTO struct {
	ArticleCategoryId        string `validate:"required,len=24"` // MongoDB ObjectID 24 位 hex
	ArticleCategoryName      string `validate:"required,max=20"` // 分类名称
	ArticleCategoryIntroduce string `validate:"required"`        // 分类介绍
}
