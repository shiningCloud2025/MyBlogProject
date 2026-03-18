package repouser

import (
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	"context"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ListCommentRequest struct {
	modeladmin.CommonPageRequest
	CommentContent *string
}

type ListCommentReplyRequest struct {
	modeladmin.CommonPageRequest
}

type CommentRepository interface {
	CreateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error)
	UpdateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error)
	DeleteComment(ctx context.Context, id primitive.ObjectID) error
	FindCommentById(ctx context.Context, id primitive.ObjectID) (*modeluser.Comment, error)
	ListComment(ctx context.Context, request *ListCommentRequest) (*modeladmin.CommonPageResponse[modeluser.Comment], error)
	CreateCommentReply(ctx context.Context, commentId primitive.ObjectID, commentReply *modeluser.CommentReply) (*modeluser.CommentReply, error)
	UpdateCommentReply(ctx context.Context, commentId primitive.ObjectID, commentReply *modeluser.CommentReply) (*modeluser.CommentReply, error)
	DeleteCommentReply(ctx context.Context, commentId primitive.ObjectID, replyId primitive.ObjectID) error
	FindCommentReplyById(ctx context.Context, commentId primitive.ObjectID, replyId primitive.ObjectID) (*modeluser.CommentReply, error)
	ListCommentReply(ctx context.Context, commentId primitive.ObjectID, request *ListCommentReplyRequest) (*modeladmin.CommonPageResponse[modeluser.CommentReply], error)
}

type commentRepo struct {
	mongoDB *mongo.Database
}

func (commentRepo *commentRepo) collection() *mongo.Collection {
	var c modeluser.Comment
	return commentRepo.mongoDB.Collection(c.CollectionName())
}

func (commentRepo *commentRepo) CreateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error) {
	res, err := commentRepo.collection().InsertOne(ctx, comment)
	if err != nil {
		return nil, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		comment.CommentId = oid
	}
	return comment, nil
}

func (commentRepo *commentRepo) UpdateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error) {
	filter := bson.M{
		"_id":     comment.CommentId,
		"deleted": bson.M{"$ne": int8(1)},
	}

	update := bson.M{
		"$set": bson.M{
			"comment_content":     comment.CommentContent,
			"comment_createdTime": comment.CommentCreatedTime,
		},
	}
	if _, err := commentRepo.collection().UpdateOne(ctx, filter, update); err != nil {
		return nil, err
	}
	return comment, nil

}

func (commentRepo *commentRepo) DeleteComment(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"deleted": int8(1)}}
	_, err := commentRepo.collection().UpdateOne(ctx, filter, update)
	return err
}

func (commentRepo *commentRepo) FindCommentById(ctx context.Context, id primitive.ObjectID) (*modeluser.Comment, error) {
	filter := bson.M{
		"_id":     id,
		"deleted": bson.M{"$ne": int8(1)},
	}
	var c modeluser.Comment
	if err := commentRepo.collection().FindOne(ctx, filter).Decode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (commentRepo *commentRepo) ListComment(ctx context.Context, request *ListCommentRequest) (*modeladmin.CommonPageResponse[modeluser.Comment], error) {
	filter := bson.M{
		"deleted": bson.M{"$ne": int8(1)},
	}
	if request.CommentContent != nil && *request.CommentContent != "" {
		filter["comment_content"] = bson.M{"$regex": "^" + *request.CommentContent}
	}

	total, err := commentRepo.collection().CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	skip := int64((page - 1) * pageSize)
	limit := int64(pageSize)

	findOpts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "comment_createdTime", Value: -1}}) // 新的在前

	cursor, err := commentRepo.collection().Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []modeluser.Comment
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeluser.Comment]{
		Data:      list,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil
}

func (commentRepo *commentRepo) CreateCommentReply(ctx context.Context, commentId primitive.ObjectID, commentReply *modeluser.CommentReply) (*modeluser.CommentReply, error) {
	if commentReply.ReplyId.IsZero() {
		commentReply.ReplyId = primitive.NewObjectID()
	}

	filter := bson.M{
		"_id":     commentId,
		"deleted": bson.M{"$ne": int8(1)},
	}
	update := bson.M{
		"$push": bson.M{
			"comment_reply": commentReply,
		},
	}

	if _, err := commentRepo.collection().UpdateOne(ctx, filter, update); err != nil {
		return nil, err
	}
	return commentReply, nil
}

func (commentRepo *commentRepo) UpdateCommentReply(ctx context.Context, commentId primitive.ObjectID, commentReply *modeluser.CommentReply) (*modeluser.CommentReply, error) {
	filter := bson.M{
		"_id":     commentId,
		"deleted": bson.M{"$ne": int8(1)},
	}
	update := bson.M{
		"$set": bson.M{
			"comment_reply.$[r].reply_content":     commentReply.ReplyContent,
			"comment_reply.$[r].reply_createdTime": commentReply.ReplyCreatedTime,
		},
	}
	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"r.reply_id": commentReply.ReplyId},
		},
	}
	opts := options.Update().SetArrayFilters(arrayFilters)

	if _, err := commentRepo.collection().UpdateOne(ctx, filter, update, opts); err != nil {
		return nil, err
	}
	return commentReply, nil
}

func (commentRepo *commentRepo) DeleteCommentReply(ctx context.Context, commentId primitive.ObjectID, replyId primitive.ObjectID) error {
	filter := bson.M{
		"_id":     commentId,
		"deleted": bson.M{"$ne": int8(1)},
	}
	update := bson.M{
		"$set": bson.M{
			"comment_reply.$[r].deleted": int8(1),
		},
	}
	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"r.reply_id": replyId},
		},
	}
	opts := options.Update().SetArrayFilters(arrayFilters)

	_, err := commentRepo.collection().UpdateOne(ctx, filter, update, opts)
	return err
}

func (commentRepo *commentRepo) FindCommentReplyById(ctx context.Context, commentId primitive.ObjectID, replyId primitive.ObjectID) (*modeluser.CommentReply, error) {
	filter := bson.M{
		"_id":     commentId,
		"deleted": bson.M{"$ne": int8(1)},
	}
	proj := options.FindOne().SetProjection(bson.M{
		"comment_reply": bson.M{
			"$elemMatch": bson.M{"reply_id": replyId, "deleted": int8(0)},
		},
	})

	var c modeluser.Comment
	if err := commentRepo.collection().FindOne(ctx, filter, proj).Decode(&c); err != nil {
		return nil, err
	}
	if len(c.CommentReply) == 0 {
		return nil, mongo.ErrNoDocuments
	}
	return &c.CommentReply[0], nil
}

func (commentRepo *commentRepo) ListCommentReply(ctx context.Context, commentId primitive.ObjectID, request *ListCommentReplyRequest) (*modeladmin.CommonPageResponse[modeluser.CommentReply], error) {
	filter := bson.M{
		"_id":     commentId,
		"deleted": bson.M{"$ne": int8(1)},
	}
	proj := options.FindOne().SetProjection(bson.M{
		"comment_reply": 1,
	})
	var c modeluser.Comment
	if err := commentRepo.collection().FindOne(ctx, filter, proj).Decode(&c); err != nil {
		return nil, err
	}

	var replies []modeluser.CommentReply
	for _, rpl := range c.CommentReply {
		if rpl.Deleted != nil && *rpl.Deleted == 1 {
			continue
		}
		replies = append(replies, rpl)
	}

	sort.Slice(replies, func(i, j int) bool {
		if replies[i].ReplyCreatedTime == nil {
			return false
		}
		if replies[j].ReplyCreatedTime == nil {
			return true
		}
		return replies[i].ReplyCreatedTime.After(*replies[j].ReplyCreatedTime)
	})

	page := request.Page
	if page <= 0 {
		page = 1
	}
	pageSize := request.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	total := int64(len(replies))
	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	start := (page - 1) * pageSize
	if start >= len(replies) {
		start = len(replies)
	}
	end := start + pageSize
	if end > len(replies) {
		end = len(replies)
	}
	data := replies[start:end]

	resp := &modeladmin.CommonPageResponse[modeluser.CommentReply]{
		Data:      data,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil
}

func NewCommentRepository(mongoDB *mongo.Database) CommentRepository {
	return &commentRepo{mongoDB: mongoDB}
}
