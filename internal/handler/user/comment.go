package handleruser

import (
	commentpb "MyBlogProject/gen/api/user/comment"
	dtouser "MyBlogProject/internal/dto/user"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	modeluser "MyBlogProject/internal/model/user"
	repouser "MyBlogProject/internal/repo/user"
	srvuser "MyBlogProject/internal/service/user"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CommentHandler struct {
	commentpb.UnimplementedCommentServiceServer
	srv       srvuser.CommentService
	validator *validator.Validate
}

func (h *CommentHandler) CreateComment(ctx context.Context, req *commentpb.CreateCommentRequest) (*commentpb.CommentResult, error) {
	dto := dtouser.CreateCommentDTO{
		CommentUserId:  req.CommentUserId,
		CommentContent: req.CommentContent,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	now := time.Now()
	var deleted int8 = 0
	content := dto.CommentContent

	commentModel := &modeluser.Comment{
		CommentUserId:      dto.CommentUserId,
		CommentContent:     &content,
		CommentCreatedTime: &now,
		Deleted:            &deleted,
	}

	out, err := h.srv.CreateComment(ctx, commentModel)
	if err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &commentpb.CommentResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.Comment{
			CommentId:          out.CommentId.Hex(),
			CommentUserId:      out.CommentUserId,
			CommentContent:     derefString(out.CommentContent),
			CommentCreatedTime: toTimestamp(out.CommentCreatedTime),
		},
	}, nil
}

func (h *CommentHandler) UpdateComment(ctx context.Context, req *commentpb.UpdateCommentRequest) (*commentpb.CommentResult, error) {
	dto := dtouser.UpdateCommentDTO{
		CommentId:      req.CommentId,
		CommentUserId:  req.CommentUserId,
		CommentContent: req.CommentContent,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(dto.CommentId)
	if err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	// 先查，校验是否本人 & 未删除
	old, err := h.srv.FindCommentById(ctx, commentOid)
	if err != nil || old == nil || (old.Deleted != nil && *old.Deleted == 1) {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "评论不存在",
			Data: nil,
		}, nil
	}
	if old.CommentUserId != dto.CommentUserId {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "无权修改该评论",
			Data: nil,
		}, nil
	}

	content := dto.CommentContent

	commentModel := &modeluser.Comment{
		CommentId:          commentOid,
		CommentUserId:      old.CommentUserId,
		CommentContent:     &content,
		CommentCreatedTime: old.CommentCreatedTime, // 保留原始创建时间
		Deleted:            old.Deleted,
	}

	out, err := h.srv.UpdateComment(ctx, commentModel)
	if err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &commentpb.CommentResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.Comment{
			CommentId:          out.CommentId.Hex(),
			CommentUserId:      out.CommentUserId,
			CommentContent:     derefString(out.CommentContent),
			CommentCreatedTime: toTimestamp(out.CommentCreatedTime),
		},
	}, nil
}

func (h *CommentHandler) DeleteComment(ctx context.Context, req *commentpb.DeleteCommentRequest) (*commentpb.CommentResult, error) {
	if req.CommentId == "" || len(req.CommentId) != 24 {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}
	if req.CommentUserId <= 0 {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentUserId 必须大于 0",
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	// 校验是否本人 & 未删除
	old, err := h.srv.FindCommentById(ctx, commentOid)
	if err != nil || old == nil || (old.Deleted != nil && *old.Deleted == 1) {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "评论不存在",
			Data: nil,
		}, nil
	}
	if old.CommentUserId != req.CommentUserId {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "无权删除该评论",
			Data: nil,
		}, nil
	}

	if err := h.srv.DeleteComment(ctx, commentOid); err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &commentpb.CommentResult{
		Code: 200,
		Msg:  "success",
		Data: nil,
	}, nil
}

func (h *CommentHandler) FindCommentById(ctx context.Context, req *commentpb.FindCommentByIdRequest) (*commentpb.CommentResult, error) {
	if req.CommentId == "" || len(req.CommentId) != 24 {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindCommentById(ctx, commentOid)
	if err != nil || out == nil || (out.Deleted != nil && *out.Deleted == 1) {
		return &commentpb.CommentResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "评论不存在",
			Data: nil,
		}, nil
	}

	return &commentpb.CommentResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.Comment{
			CommentId:          out.CommentId.Hex(),
			CommentUserId:      out.CommentUserId,
			CommentContent:     derefString(out.CommentContent),
			CommentCreatedTime: toTimestamp(out.CommentCreatedTime),
		},
	}, nil
}

func (h *CommentHandler) ListComment(ctx context.Context, req *commentpb.ListCommentRequest) (*commentpb.ListCommentResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	var contentPtr *string
	if req.CommentContent != "" {
		c := req.CommentContent
		contentPtr = &c
	}

	repoReq := &repouser.ListCommentRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		CommentContent: contentPtr,
	}

	pageData, err := h.srv.ListComment(ctx, repoReq)
	if err != nil {
		return &commentpb.ListCommentResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*commentpb.Comment, 0, len(pageData.Data))
	for _, c := range pageData.Data {
		if c.Deleted != nil && *c.Deleted == 1 {
			continue
		}
		list = append(list, &commentpb.Comment{
			CommentId:          c.CommentId.Hex(),
			CommentUserId:      c.CommentUserId,
			CommentContent:     derefString(c.CommentContent),
			CommentCreatedTime: toTimestamp(c.CommentCreatedTime),
		})
	}

	return &commentpb.ListCommentResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.CommentPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func (h *CommentHandler) CreateCommentReply(ctx context.Context, req *commentpb.CreateCommentReplyRequest) (*commentpb.CommentReplyResult, error) {
	dto := dtouser.CreateCommentReplyDTO{
		CommentId:    req.CommentId,
		ReplyUserId:  req.ReplyUserId,
		ReplyContent: req.ReplyContent,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(dto.CommentId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	now := time.Now()
	var deleted int8 = 0
	content := dto.ReplyContent

	replyModel := &modeluser.CommentReply{
		ReplyUserId:      dto.ReplyUserId,
		ReplyContent:     &content,
		ReplyCreatedTime: &now,
		Deleted:          &deleted,
	}

	out, err := h.srv.CreateCommentReply(ctx, commentOid, replyModel)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &commentpb.CommentReplyResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.CommentReply{
			ReplyId:          out.ReplyId.Hex(),
			ReplyUserId:      out.ReplyUserId,
			ReplyContent:     derefString(out.ReplyContent),
			ReplyCreatedTime: toTimestamp(out.ReplyCreatedTime),
		},
	}, nil
}

func (h *CommentHandler) UpdateCommentReply(ctx context.Context, req *commentpb.UpdateCommentReplyRequest) (*commentpb.CommentReplyResult, error) {
	dto := dtouser.UpdateCommentReplyDTO{
		CommentId:    req.CommentId,
		ReplyId:      req.ReplyId,
		ReplyUserId:  req.ReplyUserId,
		ReplyContent: req.ReplyContent,
	}

	if err := h.validator.Struct(dto); err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(dto.CommentId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}
	replyOid, err := primitive.ObjectIDFromHex(dto.ReplyId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "replyId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	// 先查，校验是否本人 & 未删除
	old, err := h.srv.FindCommentReplyById(ctx, commentOid, replyOid)
	if err != nil || old == nil || (old.Deleted != nil && *old.Deleted == 1) {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "回复不存在",
			Data: nil,
		}, nil
	}
	if old.ReplyUserId != dto.ReplyUserId {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "无权修改该回复",
			Data: nil,
		}, nil
	}

	content := dto.ReplyContent

	replyModel := &modeluser.CommentReply{
		ReplyId:          replyOid,
		ReplyUserId:      old.ReplyUserId,
		ReplyContent:     &content,
		ReplyCreatedTime: old.ReplyCreatedTime,
		Deleted:          old.Deleted,
	}

	out, err := h.srv.UpdateCommentReply(ctx, commentOid, replyModel)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &commentpb.CommentReplyResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.CommentReply{
			ReplyId:          out.ReplyId.Hex(),
			ReplyUserId:      out.ReplyUserId,
			ReplyContent:     derefString(out.ReplyContent),
			ReplyCreatedTime: toTimestamp(out.ReplyCreatedTime),
		},
	}, nil
}

func (h *CommentHandler) DeleteCommentReply(ctx context.Context, req *commentpb.DeleteCommentReplyRequest) (*commentpb.CommentReplyResult, error) {
	if req.CommentId == "" || len(req.CommentId) != 24 ||
		req.ReplyId == "" || len(req.ReplyId) != 24 {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 和 replyId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}
	if req.ReplyUserId <= 0 {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "replyUserId 必须大于 0",
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}
	replyOid, err := primitive.ObjectIDFromHex(req.ReplyId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "replyId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	// 校验是否本人 & 未删除
	old, err := h.srv.FindCommentReplyById(ctx, commentOid, replyOid)
	if err != nil || old == nil || (old.Deleted != nil && *old.Deleted == 1) {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "回复不存在",
			Data: nil,
		}, nil
	}
	if old.ReplyUserId != req.ReplyUserId {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "无权删除该回复",
			Data: nil,
		}, nil
	}

	if err := h.srv.DeleteCommentReply(ctx, commentOid, replyOid); err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	return &commentpb.CommentReplyResult{
		Code: 200,
		Msg:  "success",
		Data: nil,
	}, nil
}

func (h *CommentHandler) FindCommentReplyById(ctx context.Context, req *commentpb.FindCommentReplyByIdRequest) (*commentpb.CommentReplyResult, error) {
	if req.CommentId == "" || len(req.CommentId) != 24 ||
		req.ReplyId == "" || len(req.ReplyId) != 24 {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 和 replyId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}
	replyOid, err := primitive.ObjectIDFromHex(req.ReplyId)
	if err != nil {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "replyId 必须是有效的 24 位 hex",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindCommentReplyById(ctx, commentOid, replyOid)
	if err != nil || out == nil || (out.Deleted != nil && *out.Deleted == 1) {
		return &commentpb.CommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "回复不存在",
			Data: nil,
		}, nil
	}

	return &commentpb.CommentReplyResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.CommentReply{
			ReplyId:          out.ReplyId.Hex(),
			ReplyUserId:      out.ReplyUserId,
			ReplyContent:     derefString(out.ReplyContent),
			ReplyCreatedTime: toTimestamp(out.ReplyCreatedTime),
		},
	}, nil
}

func (h *CommentHandler) ListCommentReply(ctx context.Context, req *commentpb.ListCommentReplyRequest) (*commentpb.ListCommentReplyResult, error) {
	if req.CommentId == "" || len(req.CommentId) != 24 {
		return &commentpb.ListCommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须为 24 位 hex 字符串",
			Data: nil,
		}, nil
	}

	commentOid, err := primitive.ObjectIDFromHex(req.CommentId)
	if err != nil {
		return &commentpb.ListCommentReplyResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "commentId 必须是有效的 24 位 hex",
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

	repoReq := &repouser.ListCommentReplyRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
	}

	pageData, err := h.srv.ListCommentReply(ctx, commentOid, repoReq)
	if err != nil {
		return &commentpb.ListCommentReplyResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*commentpb.CommentReply, 0, len(pageData.Data))
	for _, r := range pageData.Data {
		if r.Deleted != nil && *r.Deleted == 1 {
			continue
		}
		list = append(list, &commentpb.CommentReply{
			ReplyId:          r.ReplyId.Hex(),
			ReplyUserId:      r.ReplyUserId,
			ReplyContent:     derefString(r.ReplyContent),
			ReplyCreatedTime: toTimestamp(r.ReplyCreatedTime),
		})
	}

	return &commentpb.ListCommentReplyResult{
		Code: 200,
		Msg:  "success",
		Data: &commentpb.CommentReplyPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewCommentHandler(srv srvuser.CommentService) *CommentHandler {
	return &CommentHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
