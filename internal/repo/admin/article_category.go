package repoadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ListArticleCategoryRequest struct {
	modeladmin.CommonPageRequest
	ArticleCategoryName      string `form:"articleCategoryName" json:"articleCategoryName"`
	ArticleCategoryIntroduce string `form:"articleCategoryIntroduce" json:"articleCategoryIntroduce"`
}

type ArticleCategoryRepository interface {
	CreateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error)
	UpdateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error)
	FindById(ctx context.Context, id primitive.ObjectID) (*modeladmin.ArticleCategory, error)
	ListArticleCategory(ctx context.Context, request *ListArticleCategoryRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleCategory], error)
}

type articleCategoryRepo struct {
	mongoDB *mongo.Database
}

func (articleCategoryRepo *articleCategoryRepo) collection() *mongo.Collection {
	var ac modeladmin.ArticleCategory
	return articleCategoryRepo.mongoDB.Collection(ac.CollectionName())
}

func (articleCategoryRepo *articleCategoryRepo) CreateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error) {
	res, err := articleCategoryRepo.collection().InsertOne(ctx, category)
	if err != nil {
		return nil, err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		category.ArticleCategoryId = oid
	}
	return category, nil
}

func (articleCategoryRepo *articleCategoryRepo) UpdateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error) {
	filter := bson.M{"_id": category.ArticleCategoryId}
	update := bson.M{
		"$set": bson.M{
			"articleCategory_name":      category.ArticleCategoryName,
			"articleCategory_introduce": category.ArticleCategoryIntroduce,
		},
	}
	if _, err := articleCategoryRepo.collection().UpdateOne(ctx, filter, update); err != nil {
		return nil, err
	}
	return category, nil
}

func (articleCategoryRepo *articleCategoryRepo) FindById(ctx context.Context, id primitive.ObjectID) (*modeladmin.ArticleCategory, error) {
	filter := bson.M{"_id": id}

	var category modeladmin.ArticleCategory
	if err := articleCategoryRepo.collection().FindOne(ctx, filter).Decode(&category); err != nil {
		return nil, err
	}
	return &category, nil
}

func (articleCategoryRepo *articleCategoryRepo) ListArticleCategory(ctx context.Context, request *ListArticleCategoryRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleCategory], error) {
	filter := bson.M{}
	if request.ArticleCategoryName != "" {
		filter["articleCategory_name"] = bson.M{"$regex": "^" + request.ArticleCategoryName}
	}
	if request.ArticleCategoryIntroduce != "" {
		filter["articleCategory_introduce"] = bson.M{"$regex": "^" + request.ArticleCategoryIntroduce}
	}

	// 统计总数
	total, err := articleCategoryRepo.collection().CountDocuments(ctx, filter)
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

	// 查询当前页
	findOpts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "_id", Value: -1}})
	/**
	  cursor 是“结果集的指针/游标”，类似 MySQL 里查出来的一堆行，只是 Mongo 用一个 *mongo.Cursor 对象来表示。
	*/
	cursor, err := articleCategoryRepo.collection().Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []modeladmin.ArticleCategory
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}

	totalPage := (total + int64(pageSize) - 1) / int64(pageSize)

	resp := &modeladmin.CommonPageResponse[modeladmin.ArticleCategory]{
		Data:      list,
		Total:     total,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Page:      page,
	}
	return resp, nil

}

func NewArticleCategoryRepository(mongoDB *mongo.Database) ArticleCategoryRepository {
	return &articleCategoryRepo{mongoDB: mongoDB}
}
