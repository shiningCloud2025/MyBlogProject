package modeluser

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CommentReply struct {
	ReplyId          primitive.ObjectID `bson:"reply_id" json:"reply_id"`
	ReplyUserId      int64              `bson:"reply_userId"      json:"replyUserId"`      // 回复人ID
	ReplyContent     *string            `bson:"reply_content"     json:"replyContent"`     // 回复内容
	ReplyCreatedTime *time.Time         `bson:"reply_createdTime" json:"replyCreatedTime"` // 回复时间
	Deleted          *int8              `bson:"deleted"           json:"deleted"`          // 逻辑删除 0-正常 1-已删除
}

type Comment struct {
	CommentId           primitive.ObjectID `bson:"_id,omitempty"          json:"commentId"`           // 留言ID
	CommentUserId       int64              `bson:"comment_userId"         json:"commentUserId"`       // 留言人ID
	CommentContent      *string            `bson:"comment_content"        json:"commentContent"`      // 留言内容
	CommentCreatedTime  *time.Time         `bson:"comment_createdTime"    json:"commentCreatedTime"`  // 留言时间
	CommentCollectionId []int64            `bson:"comment_collectionId"   json:"commentCollectionId"` // 收藏该留言的用户ID列表
	Deleted             *int8              `bson:"deleted"                json:"deleted"`             // 逻辑删除 0-正常 1-已删除
	CommentReply        []CommentReply     `bson:"comment_reply"          json:"commentReply"`        // 回复列表
}

func (Comment) CollectionName() string {
	return "myblog_comment"
}
