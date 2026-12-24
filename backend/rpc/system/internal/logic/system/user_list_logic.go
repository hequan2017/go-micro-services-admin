package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserListLogic {
	return &UserListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UserList 分页查询用户。
func (l *UserListLogic) UserList(in *pb.UserListReq) (*pb.UserListResp, error) {
	offset, limit := database.Pagination(in.Page, in.PageSize, maxPageSize)
	users, total, err := l.svcCtx.Users.List(l.ctx, model.UserQuery{
		Keyword: in.Keyword,
		Status:  in.Status,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*pb.User, 0, len(users))
	for _, user := range users {
		list = append(list, toPBUser(user))
	}
	return &pb.UserListResp{Total: total, List: list}, nil
}
