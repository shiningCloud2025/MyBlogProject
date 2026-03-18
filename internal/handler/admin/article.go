package handleradmin

import (
	articlepb "MyBlogProject/gen/api/admin/article"
	dtoadmin "MyBlogProject/internal/dto/admin"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ArticleHandler struct {
	articlepb.UnimplementedArticleServiceServer
	srv       srvadmin.ArticleService
	validator *validator.Validate
}

func (h *ArticleHandler) CreateArticle(ctx context.Context, req *articlepb.CreateArticleRequest) (*articlepb.ArticleResult, error) {
	dto := dtoadmin.CreateArticleDTO{
		ArticleCategory: req.ArticleCategory,
		ArticleTitle:    req.ArticleTitle,
		ArticleCover:    req.ArticleCover,
		ArticleContext:  req.ArticleContext,
		ArticleStatus:   int8(req.ArticleStatus),
	}

	if err := h.validator.Struct(dto); err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	// 分类ID 转 ObjectID
	categoryOid, err := primitive.ObjectIDFromHex(dto.ArticleCategory)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleCategory 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	now := time.Now()
	var deleted int8 = 0

	model := &modeladmin.Article{
		ArticleCategory:    categoryOid,
		ArticleTitle:       &dto.ArticleTitle,
		ArticleCover:       &dto.ArticleCover,
		ArticleContext:     &dto.ArticleContext,
		ArticleStatus:      &dto.ArticleStatus,
		ArticleCreatedTime: &now,
		ArticleUpdatedTime: &now,
		Deleted:            &deleted,
	}

	out, err := h.srv.CreateArticle(ctx, model)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &articlepb.ArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &articlepb.Article{
			ArticleId:          out.ArticleId.Hex(),
			ArticleCategory:    out.ArticleCategory.Hex(),
			ArticleTitle:       derefString(out.ArticleTitle),
			ArticleCover:       derefString(out.ArticleCover),
			ArticleContext:     derefString(out.ArticleContext),
			ArticleStatus:      int32(derefInt8(out.ArticleStatus)),
			ArticleCreatedTime: toTimestamp(out.ArticleCreatedTime),
			ArticleUpdatedTime: toTimestamp(out.ArticleUpdatedTime),
		},
	}, nil
}

func (h *ArticleHandler) UpdateArticle(ctx context.Context, req *articlepb.UpdateArticleRequest) (*articlepb.ArticleResult, error) {
	dto := dtoadmin.UpdateArticleDTO{
		ArticleId:       req.ArticleId,
		ArticleCategory: req.ArticleCategory,
		ArticleTitle:    req.ArticleTitle,
		ArticleCover:    req.ArticleCover,
		ArticleContext:  req.ArticleContext,
		ArticleStatus:   int8(req.ArticleStatus),
	}

	if err := h.validator.Struct(dto); err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	articleOid, err := primitive.ObjectIDFromHex(dto.ArticleId)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	categoryOid, err := primitive.ObjectIDFromHex(dto.ArticleCategory)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleCategory 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	now := time.Now()

	model := &modeladmin.Article{
		ArticleId:          articleOid,
		ArticleCategory:    categoryOid,
		ArticleTitle:       &dto.ArticleTitle,
		ArticleCover:       &dto.ArticleCover,
		ArticleContext:     &dto.ArticleContext,
		ArticleStatus:      &dto.ArticleStatus,
		ArticleUpdatedTime: &now,
	}

	out, err := h.srv.UpdateArticle(ctx, model)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &articlepb.ArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &articlepb.Article{
			ArticleId:          out.ArticleId.Hex(),
			ArticleCategory:    out.ArticleCategory.Hex(),
			ArticleTitle:       derefString(out.ArticleTitle),
			ArticleCover:       derefString(out.ArticleCover),
			ArticleContext:     derefString(out.ArticleContext),
			ArticleStatus:      int32(derefInt8(out.ArticleStatus)),
			ArticleCreatedTime: toTimestamp(out.ArticleCreatedTime),
			ArticleUpdatedTime: toTimestamp(out.ArticleUpdatedTime),
		},
	}, nil
}

// 删除文章（逻辑删除）
func (h *ArticleHandler) DeleteArticle(ctx context.Context, req *articlepb.DeleteArticleRequest) (*articlepb.ArticleResult, error) {
	if req.ArticleId == "" || len(req.ArticleId) != 24 {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	oid, err := primitive.ObjectIDFromHex(req.ArticleId)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	if err := h.srv.DeleteArticle(ctx, oid); err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	// 和 Ad 删除类似，只回一个 id 就够了
	return &articlepb.ArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &articlepb.Article{
			ArticleId: req.ArticleId,
		},
	}, nil
}

func (h *ArticleHandler) FindArticleById(ctx context.Context, req *articlepb.FindArticleByIdRequest) (*articlepb.ArticleResult, error) {
	if req.ArticleId == "" || len(req.ArticleId) != 24 {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	oid, err := primitive.ObjectIDFromHex(req.ArticleId)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "articleId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindArticleById(ctx, oid)
	if err != nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &articlepb.ArticleResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "文章不存在",
			Data: nil,
		}, nil
	}

	return &articlepb.ArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &articlepb.Article{
			ArticleId:          out.ArticleId.Hex(),
			ArticleCategory:    out.ArticleCategory.Hex(),
			ArticleTitle:       derefString(out.ArticleTitle),
			ArticleCover:       derefString(out.ArticleCover),
			ArticleContext:     derefString(out.ArticleContext),
			ArticleStatus:      int32(derefInt8(out.ArticleStatus)),
			ArticleCreatedTime: toTimestamp(out.ArticleCreatedTime),
			ArticleUpdatedTime: toTimestamp(out.ArticleUpdatedTime),
		},
	}, nil
}

func (h *ArticleHandler) ListArticle(ctx context.Context, req *articlepb.ListArticleRequest) (*articlepb.ListArticleResult, error) {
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
		oid, err := primitive.ObjectIDFromHex(req.ArticleCategory)
		if err != nil {
			return &articlepb.ListArticleResult{
				Code: int32(errs.ParamError.Code),
				Msg:  "articleCategory 必须是有效的 24 位 hex",
				Data: nil,
			}, nil
		}
		categoryPtr = &oid
	}

	var statusPtr *int8
	if req.ArticleStatus != -1 {
		s := int8(req.ArticleStatus)
		statusPtr = &s
	}

	repoReq := &repoadmin.ListArticleRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		ArticleTitle:    req.ArticleTitle,
		ArticleCategory: categoryPtr,
		ArticleStatus:   statusPtr,
	}

	pageData, err := h.srv.ListArticle(ctx, repoReq)
	if err != nil {
		return &articlepb.ListArticleResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*articlepb.Article, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		list = append(list, &articlepb.Article{
			ArticleId:          m.ArticleId.Hex(),
			ArticleCategory:    m.ArticleCategory.Hex(),
			ArticleTitle:       derefString(m.ArticleTitle),
			ArticleCover:       derefString(m.ArticleCover),
			ArticleContext:     derefString(m.ArticleContext),
			ArticleStatus:      int32(derefInt8(m.ArticleStatus)),
			ArticleCreatedTime: toTimestamp(m.ArticleCreatedTime),
			ArticleUpdatedTime: toTimestamp(m.ArticleUpdatedTime),
		})
	}

	return &articlepb.ListArticleResult{
		Code: 200,
		Msg:  "success",
		Data: &articlepb.ArticlePage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func derefInt8(p *int8) int8 {
	if p == nil {
		return 0
	}
	return *p
}

func NewArticleHandler(srv srvadmin.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
