package model

import (
	"context"
	"strings"
	"time"

	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/hequan2017/go-micro-services-admin/common/oplog"
	"gorm.io/gorm"
)

// OperationLog 是操作日志表：谁在什么时候做了什么、结果如何。
// 由 admin-api 收集、批量报上来；这张表只追加和清理，不修改已有的记录。
type OperationLog struct {
	ID     uint64 `gorm:"primaryKey" json:"id"`
	UserID uint64 `gorm:"type:bigint unsigned;not null;index" json:"userId"`
	// 用户名单独存一份：用户被删除之后，日志里仍然看得出是谁
	Username string `gorm:"type:varchar(64);not null;default:''" json:"username"`
	Module   string `gorm:"type:varchar(32);not null;default:''" json:"module"`
	Name     string `gorm:"type:varchar(64);not null;default:''" json:"name"`
	Method   string `gorm:"type:varchar(16);not null;default:''" json:"method"`
	Path     string `gorm:"type:varchar(255);not null;default:''" json:"path"`
	// 脱敏后的请求参数，JSON 文本
	Params string `gorm:"type:text" json:"params"`
	// HTTP 状态码；Code 是响应体里的业务码，0 表示成功
	StatusCode int    `gorm:"type:int;not null" json:"statusCode"`
	Code       int    `gorm:"type:int;not null" json:"code"`
	Message    string `gorm:"type:varchar(255);not null;default:''" json:"message"`
	ClientIP   string `gorm:"type:varchar(64);not null;default:''" json:"clientIp"`
	UserAgent  string `gorm:"type:varchar(255);not null;default:''" json:"userAgent"`
	DurationMs int64  `gorm:"type:bigint;not null" json:"durationMs"`

	CreatedAt time.Time `gorm:"index" json:"createdAt"`
}

func (OperationLog) TableName() string {
	return "operation_logs"
}

// OperationLogModel 封装 OperationLog 表的读写。方法返回的错误都是 *errorx.CodeError。
type OperationLogModel struct {
	db *gorm.DB
}

// NewOperationLogModel 创建数据访问对象。
func NewOperationLogModel(db *gorm.DB) *OperationLogModel {
	return &OperationLogModel{db: db}
}

// OperationLogQuery 是列表查询条件，Offset / Limit 用 database.Pagination 计算。
type OperationLogQuery struct {
	// 用户名模糊匹配
	Keyword string
	Module  string
	// nil 表示不限；true 只看失败的，false 只看成功的
	Failed *bool
	// 秒级时间戳，0 表示不限
	StartTime int64
	EndTime   int64
	Offset    int
	Limit     int
}

// maxBatch 是一次最多写入多少条操作日志，和 admin-api 攒批的上限相匹配。
const maxBatch = 500

// deleteChunk 是清理日志时每条语句最多删多少行。一次删掉上百万行会长时间锁表；
// 分成小批之后每条语句都很快，中间留出空隙给别的写入。
const deleteChunk = 5000

// InsertBatch 批量写入操作日志。
// 日志是别的服务报上来的，各个字段的长度都在这里按列宽截断，不指望调用方一定传对。
func (m *OperationLogModel) InsertBatch(ctx context.Context, logs []*OperationLog) error {
	if len(logs) == 0 {
		return nil
	}
	if len(logs) > maxBatch {
		return errorx.Newf(errorx.CodeInvalidParam, "一次最多写入 %d 条操作日志", maxBatch)
	}
	now := time.Now()
	for _, log := range logs {
		// 发送方没带时间的（或者时间早得不合理），按收到的时间算
		if log.CreatedAt.IsZero() || log.CreatedAt.Unix() <= 0 {
			log.CreatedAt = now
		}
		log.normalize()
	}
	return errorx.Wrap(m.db.WithContext(ctx).Create(&logs).Error)
}

// normalize 把各个字段截到列宽以内，按字符数截，不会切坏汉字。
func (l *OperationLog) normalize() {
	l.Username = oplog.Truncate(l.Username, oplog.MaxUsernameLength)
	l.Module = oplog.Truncate(l.Module, oplog.MaxModuleLength)
	l.Name = oplog.Truncate(l.Name, oplog.MaxNameLength)
	l.Method = oplog.Truncate(strings.ToUpper(l.Method), oplog.MaxMethodLength)
	l.Path = oplog.Truncate(l.Path, oplog.MaxPathLength)
	l.Params = oplog.TruncateParams(l.Params, oplog.MaxParamsLength)
	l.Message = oplog.Truncate(l.Message, oplog.MaxMessageLength)
	l.ClientIP = oplog.Truncate(l.ClientIP, oplog.MaxClientIPLength)
	l.UserAgent = oplog.Truncate(l.UserAgent, oplog.MaxUserAgentLength)
	if l.DurationMs < 0 {
		l.DurationMs = 0
	}
}

// List 分页查询操作日志，新的在前。
func (m *OperationLogModel) List(ctx context.Context, q OperationLogQuery) (logs []*OperationLog, total int64, err error) {
	db := m.db.WithContext(ctx).Model(&OperationLog{})
	if q.Keyword != "" {
		db = db.Where("username LIKE ?", "%"+q.Keyword+"%")
	}
	if q.Module != "" {
		db = db.Where("module = ?", q.Module)
	}
	if q.Failed != nil {
		if *q.Failed {
			db = db.Where("code <> 0")
		} else {
			db = db.Where("code = 0")
		}
	}
	if q.StartTime > 0 {
		db = db.Where("created_at >= ?", time.Unix(q.StartTime, 0))
	}
	if q.EndTime > 0 {
		db = db.Where("created_at < ?", time.Unix(q.EndTime, 0))
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	err = db.Order("id DESC").Offset(q.Offset).Limit(q.Limit).Find(&logs).Error
	if err != nil {
		return nil, 0, errorx.Wrap(err)
	}
	return logs, total, nil
}

// DeleteBefore 删除 before 之前的操作日志，返回删掉的行数。
func (m *OperationLogModel) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	var deleted int64
	for {
		result := m.db.WithContext(ctx).
			Exec("DELETE FROM operation_logs WHERE created_at < ? ORDER BY id LIMIT ?", before, deleteChunk)
		if result.Error != nil {
			return deleted, errorx.Wrap(result.Error)
		}
		deleted += result.RowsAffected
		// 不够一批，说明已经删完了
		if result.RowsAffected < deleteChunk {
			return deleted, nil
		}
		if err := ctx.Err(); err != nil {
			// 调用方不等了。已经删掉的行数照实返回
			return deleted, errorx.Wrap(err)
		}
	}
}
