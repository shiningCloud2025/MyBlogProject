package handleruser

import (
	userarticlepb "MyBlogProject/gen/api/user/article"
	dtouser "MyBlogProject/internal/dto/user"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ArticleHandler struct {
	userarticlepb.UnimplementedArticleServiceServer
	srv       srvadmin.ArticleService
	validator *validator.Validate
}

func (h *ArticleHandler) FindArticleById(ctx context.Context, req *userarticlepb.FindArticleByIdRequest) (*userarticlepb.ArticleResult, error) {
	if req.ArticleId == "" || len(req.ArticleId) != 24 {
		return &userarticlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	oid, err := primitive.ObjectIDFromHex(req.ArticleId)
	if err != nil {
		return &userarticlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindArticleById(ctx, oid)
	if err != nil {
		return &userarticlepb.ArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	// 用户端只能看到已发布的文章
	if out == nil || out.ArticleStatus == nil || *out.ArticleStatus != 1 {
		return &userarticlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "文章不存在",
			Data: nil,
		}, nil
	}

	return &userarticlepb.ArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &userarticlepb.Article{
			ArticleId:          out.ArticleId.Hex(),
			ArticleCategory:    out.ArticleCategory.Hex(),
			ArticleTitle:       derefString(out.ArticleTitle),
			ArticleCover:       derefString(out.ArticleCover),
			ArticleContext:     derefString(out.ArticleContext),
			ArticleCreatedTime: toTimestamp(out.ArticleCreatedTime),
			ArticleUpdatedTime: toTimestamp(out.ArticleUpdatedTime),
		},
	}, nil
}

func (h *ArticleHandler) ListArticle(ctx context.Context, req *userarticlepb.ListArticleRequest) (*userarticlepb.ListArticleResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	var categoryPtr *primitive.ObjectID
	if req.ArticleCategory != "" {
		if len(req.ArticleCategory) != 24 {
			return &userarticlepb.ListArticleResult{
				Code: int32(errs.ParamError.Code),
				Msg:  "articleCategory 必须为 24 位 hex 字符串",
				Data: nil,
			}, nil
		}
		oid, err := primitive.ObjectIDFromHex(req.ArticleCategory)
		if err != nil {
			return &userarticlepb.ListArticleResult{
				Code: int32(errs.ParamError.Code),
				Msg:  "articleCategory 必须是有效的 24 位 hex",
				Data: nil,
			}, nil
		}
		categoryPtr = &oid
	}

	// 用户端固定只查已发布（status=1）
	status := int8(1)
	repoReq := &repoadmin.ListArticleRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		ArticleTitle:    req.ArticleTitle,
		ArticleCategory: categoryPtr,
		ArticleStatus:   &status,
	}

	pageData, err := h.srv.ListArticle(ctx, repoReq)
	if err != nil {
		return &userarticlepb.ListArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*userarticlepb.Article, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		// 这里理论上 repo 已经过滤，只是再防御一下
		if m.ArticleStatus == nil || *m.ArticleStatus != 1 {
			continue
		}
		list = append(list, &userarticlepb.Article{
			ArticleId:          m.ArticleId.Hex(),
			ArticleCategory:    m.ArticleCategory.Hex(),
			ArticleTitle:       derefString(m.ArticleTitle),
			ArticleCover:       derefString(m.ArticleCover),
			ArticleContext:     derefString(m.ArticleContext),
			ArticleCreatedTime: toTimestamp(m.ArticleCreatedTime),
			ArticleUpdatedTime: toTimestamp(m.ArticleUpdatedTime),
		})
	}

	return &userarticlepb.ListArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &userarticlepb.ArticlePage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func (h *ArticleHandler) CreateArticleComment(ctx context.Context, req *userarticlepb.CreateArticleCommentRequest) (*userarticlepb.ArticleCommentResult, error) {
	dto := dtouser.CreateArticleCommentDTO{
		ArticleId:      req.ArticleId,
		CommentUserId:  req.CommentUserId,
		CommentContent: req.CommentContent,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	articleOid, err := primitive.ObjectIDFromHex(dto.ArticleId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	now := time.Now()
	var deleted int8 = 0
	content := dto.CommentContent

	commentModel := &modeladmin.ArticleComment{
		CommentUserId:      dto.CommentUserId,
		CommentContent:     &content,
		CommentCreatedTime: &now,
		Deleted:            &deleted,
	}

	out, err := h.srv.CreateArticleComment(ctx, articleOid, commentModel)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &userarticlepb.ArticleCommentResult{
		Code: 200,
		Msg:  "success",
		Data: &userarticlepb.ArticleComment{
			CommentId:          out.CommentId.Hex(),
			CommentUserId:      out.CommentUserId,
			CommentContent:     derefString(out.CommentContent),
			CommentCreatedTime: toTimestamp(out.CommentCreatedTime),
		},
	}, nil
}

func (h *ArticleHandler) UpdateArticleComment(ctx context.Context, req *userarticlepb.UpdateArticleCommentRequest) (*userarticlepb.ArticleCommentResult, error) {
	dto := dtouser.UpdateArticleCommentDTO{
		ArticleId:      req.ArticleId,
		CommentId:      req.CommentId,
		CommentUserId:  req.CommentUserId,
		CommentContent: req.CommentContent,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	articleOid, err := primitive.ObjectIDFromHex(dto.ArticleId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}
	commentOid, err := primitive.ObjectIDFromHex(dto.CommentId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	// 先查，校验是否本人
	old, err := h.srv.FindArticleCommentById(ctx, articleOid, commentOid)
	if err != nil || old == nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "评论不存在",
			Data: nil,
		}, nil
	}
	if old.CommentUserId != dto.CommentUserId {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "无权修改该评论",
			Data: nil,
		}, nil
	}

	content := dto.CommentContent

	commentModel := &modeladmin.ArticleComment{
		CommentId:          commentOid,
		CommentUserId:      old.CommentUserId,
		CommentContent:     &content,
		CommentCreatedTime: old.CommentCreatedTime, // 你也可以理解为“最近一次修改时间”
		Deleted:            old.Deleted,
	}

	out, err := h.srv.UpdateArticleComment(ctx, articleOid, commentModel)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &userarticlepb.ArticleCommentResult{
		Code: 200,
		Msg:  "success",
		Data: &userarticlepb.ArticleComment{
			CommentId:          out.CommentId.Hex(),
			CommentUserId:      out.CommentUserId,
			CommentContent:     derefString(out.CommentContent),
			CommentCreatedTime: toTimestamp(out.CommentCreatedTime),
		},
	}, nil
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func toTimestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func (h *ArticleHandler) DeleteArticleComment(ctx context.Context, req *userarticlepb.DeleteArticleCommentRequest) (*userarticlepb.ArticleCommentResult, error) {
	// 这里就直接基于 proto 做简单校验：条件少、逻辑简单
	if req.ArticleId == "" || len(req.ArticleId) != 24 ||
		req.CommentId == "" || len(req.CommentId) != 24 {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 和 commentId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}
	if req.CommentUserId <= 0 {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentUserId 必须大于 0",
			Data: nil,
		}, nil
	}

	articleOid, err := primitive.ObjectIDFromHex(req.ArticleId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}
	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	// 先查一遍，校验是否本人
	old, err := h.srv.FindArticleCommentById(ctx, articleOid, commentOid)
	if err != nil || old == nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "评论不存在",
			Data: nil,
		}, nil
	}
	if old.CommentUserId != req.CommentUserId {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "无权删除该评论",
			Data: nil,
		}, nil
	}

	if err := h.srv.DeleteArticleComment(ctx, articleOid, commentOid); err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &userarticlepb.ArticleCommentResult{
		Code: 200,
		Msg:  "success",
		Data: nil,
	}, nil
}

func (h *ArticleHandler) FindArticleCommentById(ctx context.Context, req *userarticlepb.FindArticleCommentByIdRequest) (*userarticlepb.ArticleCommentResult, error) {
	if req.ArticleId == "" || len(req.ArticleId) != 24 ||
		req.CommentId == "" || len(req.CommentId) != 24 {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 和 commentId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	articleOid, err := primitive.ObjectIDFromHex(req.ArticleId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}
	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindArticleCommentById(ctx, articleOid, commentOid)
	// 加一层保险,虽然我其实已经加了repo层的相关逻辑,但是保险一点
	if err != nil || out == nil || (out.Deleted != nil && *out.Deleted == 1) {
		return &userarticlepb.ArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "评论不存在",
			Data: nil,
		}, nil
	}

	return &userarticlepb.ArticleCommentResult{
		Code: 200,
		Msg:  "success",
		Data: &userarticlepb.ArticleComment{
			CommentId:          out.CommentId.Hex(),
			CommentUserId:      out.CommentUserId,
			CommentContent:     derefString(out.CommentContent),
			CommentCreatedTime: toTimestamp(out.CommentCreatedTime),
		},
	}, nil
}

func (h *ArticleHandler) ListArticleComment(ctx context.Context, req *userarticlepb.ListArticleCommentRequest) (*userarticlepb.ListArticleCommentResult, error) {
	if req.ArticleId == "" || len(req.ArticleId) != 24 {
		return &userarticlepb.ListArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	articleOid, err := primitive.ObjectIDFromHex(req.ArticleId)
	if err != nil {
		return &userarticlepb.ListArticleCommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	repoReq := &repoadmin.ListArticleCommentRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
	}

	pageData, err := h.srv.ListArticleComment(ctx, articleOid, repoReq)
	if err != nil {
		return &userarticlepb.ListArticleCommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*userarticlepb.ArticleComment, 0, len(pageData.Data))
	for _, c := range pageData.Data {
		if c.Deleted != nil && *c.Deleted == 1 {
			continue
		}
		list = append(list, &userarticlepb.ArticleComment{
			CommentId:          c.CommentId.Hex(),
			CommentUserId:      c.CommentUserId,
			CommentContent:     derefString(c.CommentContent),
			CommentCreatedTime: toTimestamp(c.CommentCreatedTime),
		})
	}

	return &userarticlepb.ListArticleCommentResult{
		Code: 200,
		Msg:  "success",
		Data: &userarticlepb.ArticleCommentPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewArticleHandler(srv srvadmin.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
