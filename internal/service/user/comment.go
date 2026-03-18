package srvuser

import (
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	repouser "MyBlogProject/internal/repo/user"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CommentService interface {
	CreateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error)
	UpdateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error)
	DeleteComment(ctx context.Context, id primitive.ObjectID) error
	FindCommentById(ctx context.Context, id primitive.ObjectID) (*modeluser.Comment, error)
	ListComment(ctx context.Context, request *repouser.ListCommentRequest) (*modeladmin.CommonPageResponse[modeluser.Comment], error)
	CreateCommentReply(ctx context.Context, commentId primitive.ObjectID, reply *modeluser.CommentReply) (*modeluser.CommentReply, error)
	UpdateCommentReply(ctx context.Context, commentId primitive.ObjectID, reply *modeluser.CommentReply) (*modeluser.CommentReply, error)
	DeleteCommentReply(ctx context.Context, commentId, replyId primitive.ObjectID) error
	FindCommentReplyById(ctx context.Context, commentId, replyId primitive.ObjectID) (*modeluser.CommentReply, error)
	ListCommentReply(ctx context.Context, commentId primitive.ObjectID, request *repouser.ListCommentReplyRequest) (*modeladmin.CommonPageResponse[modeluser.CommentReply], error)
}

type commentService struct {
	repo repouser.CommentRepository
}

func (commentService *commentService) CreateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error) {
	return commentService.repo.CreateComment(ctx, comment)
}

func (commentService *commentService) UpdateComment(ctx context.Context, comment *modeluser.Comment) (*modeluser.Comment, error) {
	return commentService.repo.UpdateComment(ctx, comment)
}

func (commentService *commentService) DeleteComment(ctx context.Context, id primitive.ObjectID) error {
	return commentService.repo.DeleteComment(ctx, id)
}

func (commentService *commentService) FindCommentById(ctx context.Context, id primitive.ObjectID) (*modeluser.Comment, error) {
	return commentService.repo.FindCommentById(ctx, id)
}

func (commentService *commentService) ListComment(ctx context.Context, request *repouser.ListCommentRequest) (*modeladmin.CommonPageResponse[modeluser.Comment], error) {
	return commentService.repo.ListComment(ctx, request)
}

func (commentService *commentService) CreateCommentReply(ctx context.Context, commentId primitive.ObjectID, reply *modeluser.CommentReply) (*modeluser.CommentReply, error) {
	return commentService.repo.CreateCommentReply(ctx, commentId, reply)
}

func (commentService *commentService) UpdateCommentReply(ctx context.Context, commentId primitive.ObjectID, reply *modeluser.CommentReply) (*modeluser.CommentReply, error) {
	return commentService.repo.UpdateCommentReply(ctx, commentId, reply)
}

func (commentService *commentService) DeleteCommentReply(ctx context.Context, commentId, replyId primitive.ObjectID) error {
	return commentService.repo.DeleteCommentReply(ctx, commentId, replyId)
}

func (commentService *commentService) FindCommentReplyById(ctx context.Context, commentId, replyId primitive.ObjectID) (*modeluser.CommentReply, error) {
	return commentService.repo.FindCommentReplyById(ctx, commentId, replyId)
}

func (commentService *commentService) ListCommentReply(ctx context.Context, commentId primitive.ObjectID, request *repouser.ListCommentReplyRequest) (*modeladmin.CommonPageResponse[modeluser.CommentReply], error) {
	return commentService.repo.ListCommentReply(ctx, commentId, request)
}

func NewCommentService(repo repouser.CommentRepository) CommentService {
	return &commentService{repo: repo}
}
