package srvadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ArticleService interface {
	CreateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error)
	UpdateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error)
	DeleteArticle(ctx context.Context, id primitive.ObjectID) error
	FindArticleById(ctx context.Context, id primitive.ObjectID) (*modeladmin.Article, error)
	ListArticle(ctx context.Context, request *repoadmin.ListArticleRequest) (*modeladmin.CommonPageResponse[modeladmin.Article], error)
	CreateArticleComment(ctx context.Context, articleId primitive.ObjectID, comment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error)
	UpdateArticleComment(ctx context.Context, articleId primitive.ObjectID, comment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error)
	DeleteArticleComment(ctx context.Context, articleId, commentId primitive.ObjectID) error
	FindArticleCommentById(ctx context.Context, articleId, commentId primitive.ObjectID) (*modeladmin.ArticleComment, error)
	ListArticleComment(ctx context.Context, articleId primitive.ObjectID, req *repoadmin.ListArticleCommentRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleComment], error)
}

type articleService struct {
	repo repoadmin.ArticleRepository
}

func (articleService *articleService) CreateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error) {
	return articleService.repo.CreateArticle(ctx, article)
}

func (articleService *articleService) UpdateArticle(ctx context.Context, article *modeladmin.Article) (*modeladmin.Article, error) {
	return articleService.repo.UpdateArticle(ctx, article)
}

func (articleService *articleService) DeleteArticle(ctx context.Context, id primitive.ObjectID) error {
	return articleService.repo.DeleteArticle(ctx, id)
}

func (articleService *articleService) FindArticleById(ctx context.Context, id primitive.ObjectID) (*modeladmin.Article, error) {
	return articleService.repo.FindArticleById(ctx, id)
}

func (articleService *articleService) ListArticle(ctx context.Context, request *repoadmin.ListArticleRequest) (*modeladmin.CommonPageResponse[modeladmin.Article], error) {
	return articleService.repo.ListArticle(ctx, request)
}

func (articleService *articleService) CreateArticleComment(ctx context.Context, articleId primitive.ObjectID, comment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error) {
	return articleService.repo.CreateArticleComment(ctx, articleId, comment)
}

func (articleService *articleService) UpdateArticleComment(ctx context.Context, articleId primitive.ObjectID, comment *modeladmin.ArticleComment) (*modeladmin.ArticleComment, error) {
	return articleService.repo.UpdateArticleComment(ctx, articleId, comment)
}

func (articleService *articleService) DeleteArticleComment(ctx context.Context, articleId, commentId primitive.ObjectID) error {
	return articleService.repo.DeleteArticleComment(ctx, articleId, commentId)
}

func (articleService *articleService) FindArticleCommentById(ctx context.Context, articleId, commentId primitive.ObjectID) (*modeladmin.ArticleComment, error) {
	return articleService.repo.FindArticleCommentById(ctx, articleId, commentId)
}

func (articleService *articleService) ListArticleComment(ctx context.Context, articleId primitive.ObjectID, req *repoadmin.ListArticleCommentRequest) (*modeladmin.CommonPageResponse[modeladmin.ArticleComment], error) {
	return articleService.repo.ListArticleComment(ctx, articleId, req)
}

func NewArticleService(repo repoadmin.ArticleRepository) ArticleService {
	return &articleService{repo: repo}
}
