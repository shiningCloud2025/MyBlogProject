package modeladmin

import "go.mongodb.org/mongo-driver/bson/primitive"

type ArticleCategory struct {
	ArticleCategoryId        primitive.ObjectID `bson:"_id,omitempty" json:"articleCategoryId"`
	ArticleCategoryName      *string            `bson:"articleCategory_name" json:"articleCategoryName"`
	ArticleCategoryIntroduce *string            `bson:"articleCategory_introduce" json:"articleCategoryIntroduce"`
}

func (ArticleCategory) CollectionName() string {
	return "myblog_articleCategory"
}
