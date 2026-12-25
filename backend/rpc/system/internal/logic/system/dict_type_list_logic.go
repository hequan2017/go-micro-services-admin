package systemlogic

import (
	"context"

	"github.com/hequan2017/go-micro-services-admin/common/database"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/model"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/internal/svc"
	"github.com/hequan2017/go-micro-services-admin/rpc/system/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type DictTypeListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDictTypeListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictTypeListLogic {
	return &DictTypeListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// DictTypeList 分页查询字典类型，按创建先后排列，带上每个类型下字典项的数量。
func (l *DictTypeListLogic) DictTypeList(in *pb.DictTypeListReq) (*pb.DictTypeListResp, error) {
	offset, limit := database.Pagination(in.Page, in.PageSize, maxPageSize)
	query := model.DictTypeQuery{Keyword: in.Keyword, Offset: offset, Limit: limit}
	if in.Status != nil {
		status := normalizeStatus(in.GetStatus())
		query.Status = &status
	}

	types, total, err := l.svcCtx.DictTypes.List(l.ctx, query)
	if err != nil {
		return nil, err
	}

	list := make([]*pb.DictType, 0, len(types))
	for _, typ := range types {
		list = append(list, toPBDictType(typ))
	}
	return &pb.DictTypeListResp{Total: total, List: list}, nil
}
