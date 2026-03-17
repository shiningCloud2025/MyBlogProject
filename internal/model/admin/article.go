package modeladmin

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ArticleComment 文章评论子文档
type ArticleComment struct {
	CommentId          primitive.ObjectID `bson:"comment_id" json:"commentId"`
	CommentUserId      int64              `bson:"comment_userId"      json:"commentUserId"`      // 评论用户ID
	CommentContent     *string            `bson:"comment_content"     json:"commentContent"`     // 评论内容
	CommentCreatedTime *time.Time         `bson:"comment_createdTime" json:"commentCreatedTime"` // 评论时间
	Deleted            *int8              `bson:"deleted"             json:"deleted"`
}

type Article struct {
	ArticleId           primitive.ObjectID `bson:"_id,omitempty" json:"articleId"`                  // 文章ID
	ArticleCategory     primitive.ObjectID `bson:"article_category" json:"articleCategory"`         // 所属分类ID 逻辑外键
	ArticleTitle        *string            `bson:"article_title"  json:"articleTitle"`              // 文章标题
	ArticleCover        *string            `bson:"article_cover"  json:"articleCover"`              // 封面图 OSS 地址
	ArticleContext      *string            `bson:"article_context" json:"articleContext"`           // 文章正文（富文本）
	ArticleStatus       *int8              `bson:"article_status"       json:"articleStatus"`       // 状态 0-草稿 1-已发布
	ArticleCollectionId []int64            `bson:"article_collectionId" json:"articleCollectionId"` // 收藏用户ID列表
	ArticleComment      []ArticleComment   `bson:"article_comment"      json:"articleComment"`      // 评论列表
	ArticleCreatedTime  *time.Time         `bson:"article_createdTime"  json:"articleCreatedTime"`  // 创建时间
	ArticleUpdatedTime  *time.Time         `bson:"article_updatedTime"  json:"articleUpdatedTime"`  // 最后更新时间
	Deleted             *int8              `bson:"deleted"              json:"deleted"`             // 逻辑删除 0-正常 1-已删除
}

func (Article) CollectionName() string {
	return "myblog_article"
}
