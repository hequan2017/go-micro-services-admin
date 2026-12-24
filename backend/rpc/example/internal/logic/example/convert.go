package examplelogic

import (
	"unicode/utf8"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/example/pb"
)

// maxPageSize 是单页条数上限，防止一次查太多。
const maxPageSize = 100

// toArticle 把数据模型转成 gRPC 消息。
func toArticle(a *model.Article) *pb.Article {
	return &pb.Article{
		Id:        a.ID,
		Title:     a.Title,
		Content:   a.Content,
		Status:    a.Status,
		CreatedAt: a.CreatedAt.Unix(),
		UpdatedAt: a.UpdatedAt.Unix(),
	}
}

// validateTitle 校验标题非空且不超过表结构允许的长度。
func validateTitle(title string) error {
	length := utf8.RuneCountInString(title)
	if length == 0 || length > model.MaxTitleLength {
		return errorx.Newf(errorx.CodeInvalidParam, "标题不能为空，且不能超过 %d 个字符", model.MaxTitleLength)
	}
	return nil
}

// validateContent 校验内容不超过列结构允许的长度，否则要到写库时才会报错。
func validateContent(content string) error {
	if len(content) > model.MaxContentLength {
		return errorx.Newf(errorx.CodeInvalidParam, "内容太长，请精简到 %d 字以内", model.MaxContentLength/3)
	}
	return nil
}

// normalizeStatus 把状态归一到"发布"或"草稿"，其它值都当作草稿。
func normalizeStatus(status uint32) uint32 {
	if status == model.StatusPublished {
		return model.StatusPublished
	}
	return model.StatusDraft
}
