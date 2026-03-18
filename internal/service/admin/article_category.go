package srvadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ArticleCategoryService interface {
	CreateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error)
	UpdateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error)
	FindById(ctx context.Context, id primitive.ObjectID) (*modeladmin.ArticleCategory, error)
	ListArticleCategory(ctx context.Context, request *repoadmin.ListArticleCategoryRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleCategory], error)
}

type articleCategoryService struct {
	repo repoadmin.ArticleCategoryRepository
}

func (articleCategoryService *articleCategoryService) CreateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error) {
	return articleCategoryService.repo.CreateArticleCategory(ctx, category)
}

func (articleCategoryService *articleCategoryService) UpdateArticleCategory(ctx context.Context, category *modeladmin.ArticleCategory) (*modeladmin.ArticleCategory, error) {
	return articleCategoryService.repo.UpdateArticleCategory(ctx, category)
}

func (articleCategoryService *articleCategoryService) FindById(ctx context.Context, id primitive.ObjectID) (*modeladmin.ArticleCategory, error) {
	return articleCategoryService.repo.FindById(ctx, id)
}

func (articleCategoryService *articleCategoryService) ListArticleCategory(ctx context.Context, request *repoadmin.ListArticleCategoryRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleCategory], error) {
	return articleCategoryService.repo.ListArticleCategory(ctx, request)
}

func NewArticleCategoryService(repo repoadmin.ArticleCategoryRepository) ArticleCategoryService {
	return &articleCategoryService{repo: repo}
}
