package repoadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	"context"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ListArticleRequest struct {
	modeladmin.CommonPageRequest
	ArticleTitle    string
	ArticleCategory *primitive.ObjectID
	ArticleStatus   *int8
}

type ListArticleCommentRequest struct {
	modeladmin.CommonPageRequest
}

type ArticleRepository interface {
	CreateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error)
	UpdateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error)
	DeleteArticle(ctx context.Context, id primitive.ObjectID) error
	FindArticleById(ctx context.Context, id primitive.ObjectID) (*modeladmin.Article, error)
	ListArticle(ctx context.Context, request *ListArticleRequest) (*modeladmin.CommonPageResponse[modeladmin.Article], error)
	CreateArticleComment(ctx context.Context, articleId primitive.ObjectID, articleComment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error)
	UpdateArticleComment(ctx context.Context, articleId primitive.ObjectID, articleComment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error)
	DeleteArticleComment(ctx context.Context, articleId primitive.ObjectID, commentId primitive.ObjectID) error
	FindArticleCommentById(ctx context.Context, articleId primitive.ObjectID, commentId primitive.ObjectID) (*modeladmin.ArticleComment, error)
	ListArticleComment(ctx context.Context, articleId primitive.ObjectID, req *ListArticleCommentRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleComment], error)
}

type articleRepo struct {
	mongoDB *mongo.Database
}

func (articleRepo *articleRepo) collection() *mongo.Collection {
	var article modeladmin.Article
	return articleRepo.mongoDB.Collection(article.CollectionName())
}

func (articleRepo *articleRepo) CreateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error) {
	res, err := articleRepo.collection().InsertOne(ctx, article)
	if err != nil {
		return nil, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		article.ArticleId = oid
	}
	return article, nil
}

func (articleRepo *articleRepo) UpdateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error) {
	filter := bson.M{"_id": article.ArticleId}

	update := bson.M{"$set": bson.M{
		"article_category":    article.ArticleCategory,
		"article_title":       article.ArticleTitle,
		"article_cover":       article.ArticleCover,
		"article_context":     article.ArticleContext,
		"article_status":      article.ArticleStatus,
		"article_updatedTime": article.ArticleUpdatedTime,
	}}

	if _, err := articleRepo.collection().UpdateOne(ctx, filter, update); err != nil {
		return nil, err
	}
	return article, nil

}

func (articleRepo *articleRepo) DeleteArticle(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"deleted": int8(1)}}
	_, err := articleRepo.collection().UpdateOne(ctx, filter, update)
	return err
}

func (articleRepo *articleRepo) FindArticleById(ctx context.Context, id primitive.ObjectID) (*modeladmin.Article, error) {
	filter := bson.M{
		"_id":     id,
		"deleted": bson.M{"$ne": int8(1)},
	}
	var article modeladmin.Article
	if err := articleRepo.collection().FindOne(ctx, filter).Decode(&article); err != nil {
		return nil, err
	}
	return &article, nil
}

func (articleRepo *articleRepo) ListArticle(ctx context.Context, request *ListArticleRequest) (*modeladmin.CommonPageResponse[modeladmin.Article], error) {
	filter := bson.M{
		"deleted": bson.M{"$ne": int8(1)},
	}

	if request.ArticleTitle != "" {
		filter["article_title"] = bson.M{"$regex": "^" + request.ArticleTitle}
	}
	if request.ArticleCategory != nil {
		filter["article_category"] = *request.ArticleCategory
	}
	if request.ArticleStatus != nil {
		filter["article_status"] = *request.ArticleStatus
	}

	// 统计总数
	total, err := articleRepo.collection().CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	// 分页兜底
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

	// 查询当前页，按创建时间倒序
	findOpts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "article_createdTime", Value: -1}})

	cursor, err := articleRepo.collection().Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []modeladmin.Article
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeladmin.Article]{
		Data:      list,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil

}

func (articleRepo *articleRepo) CreateArticleComment(ctx context.Context, articleId primitive.ObjectID, articleComment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error) {
	if articleComment.CommentId.IsZero() {
		articleComment.CommentId = primitive.NewObjectID()
	}

	filter := bson.M{
		"_id":     articleId,
		"deleted": bson.M{"$ne": int8(1)},
	}

	update := bson.M{
		"$push": bson.M{
			"article_comment": articleComment,
		},
	}

	if _, err := articleRepo.collection().UpdateOne(ctx, filter, update); err != nil {
		return nil, err
	}
	return articleComment, nil
}

func (articleRepo *articleRepo) UpdateArticleComment(ctx context.Context, articleId primitive.ObjectID, articleComment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error) {
	filter := bson.M{
		"_id": articleId, "deleted": bson.M{"$ne": int8(1)},
	}
	update := bson.M{
		"$set": bson.M{
			"article_comment.$[c].comment_content":     articleComment.CommentContent,
			"article_comment.$[c].comment_createdTime": articleComment.CommentCreatedTime,
		},
	}

	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"c.comment_id": articleComment.CommentId},
		},
	}
	updateOpts := options.Update().SetArrayFilters(arrayFilters)

	if _, err := articleRepo.collection().UpdateOne(ctx, filter, update, updateOpts); err != nil {
		return nil, err
	}
	return articleComment, nil
}

func (articleRepo *articleRepo) DeleteArticleComment(ctx context.Context, articleId primitive.ObjectID, commentId primitive.ObjectID) error {
	filter := bson.M{
		"_id":     articleId,
		"deleted": bson.M{"$ne": int8(1)},
	}

	update := bson.M{
		"$set": bson.M{
			"article_comment.$[c].deleted": int8(1),
		},
	}

	arrayFilters := options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"c.comment_id": commentId},
		},
	}
	updateOpts := options.Update().SetArrayFilters(arrayFilters)

	_, err := articleRepo.collection().UpdateOne(ctx, filter, update, updateOpts)
	return err
}

func (articleRepo *articleRepo) FindArticleCommentById(ctx context.Context, articleId primitive.ObjectID, commentId primitive.ObjectID) (*modeladmin.ArticleComment, error) {
	filter := bson.M{
		"_id":     articleId,
		"deleted": bson.M{"$ne": int8(1)},
	}

	proj := options.FindOne().SetProjection(bson.M{
		"article_comment": bson.M{
			"$elemMatch": bson.M{"comment_id": commentId, "deleted": int8(0)},
		},
	})

	var article modeladmin.Article
	if err := articleRepo.collection().FindOne(ctx, filter, proj).Decode(&article); err != nil {
		return nil, err
	}

	if len(article.ArticleComment) == 0 {
		return nil, mongo.ErrNoDocuments
	}
	return &article.ArticleComment[0], nil
}

func (articleRepo *articleRepo) ListArticleComment(ctx context.Context, articleId primitive.ObjectID, req *ListArticleCommentRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleComment], error) {
	filter := bson.M{
		"_id":     articleId,
		"deleted": bson.M{"$ne": int8(1)},
	}

	proj := options.FindOne().SetProjection(bson.M{
		"article_comment": 1,
	})

	var article modeladmin.Article
	if err := articleRepo.collection().FindOne(ctx, filter, proj).Decode(&article); err != nil {
		return nil, err
	}

	var comments []modeladmin.ArticleComment
	for i := range article.ArticleComment {
		c := article.ArticleComment[i]
		if c.Deleted != nil && *c.Deleted == 1 {
			continue
		}
		comments = append(comments, c)
	}

	sort.Slice(comments, func(i, j int) bool {
		if comments[i].CommentCreatedTime == nil {
			return false
		}
		if comments[j].CommentCreatedTime == nil {
			return true
		}
		return comments[i].CommentCreatedTime.After(*comments[j].CommentCreatedTime)
	})

	// 分页兜底
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	total := int64(len(comments))
	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	start := (page - 1) * pageSize
	if start >= len(comments) {
		start = len(comments)
	}
	end := start + pageSize
	if end > len(comments) {
		end = len(comments)
	}
	data := comments[start:end]

	resp := &modeladmin.CommonPageResponse[modeladmin.ArticleComment]{
		Data:      data,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil

}

func NewArticleRepository(mongoDB *mongo.Database) ArticleRepository {
	return &articleRepo{mongoDB: mongoDB}
}
