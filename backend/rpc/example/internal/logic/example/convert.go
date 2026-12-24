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
