// Package database 封装 GORM 的连接和迁移，各 RPC 服务用它初始化自己独占的库。
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"time"

	gosqlmysql "github.com/go-sql-driver/mysql"
	"github.com/hequan2017/go-micro-services-admin/common/errorx"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// DatabaseConf 是数据库连接配置，各服务的 Config 直接内嵌它，yaml 里写在顶层。
type DatabaseConf struct {
	// DSN，形如 user:pass@tcp(127.0.0.1:3306)/dbname。
	// charset、parseTime、loc、tls 没写的话会自动补默认值。
	DataSource string
	// 连接池
	MaxOpenConns    int           `json:",default=100"`
	MaxIdleConns    int           `json:",default=10"`
	ConnMaxLifetime time.Duration `json:",default=1h"`
	// 慢 SQL 阈值，超过会打日志；0 表示不记录
	SlowThreshold time.Duration `json:",default=1s"`
}

// MustConnect 连接数据库：库不存在时自动创建，然后迁移 models 的表结构。
// 任何一步失败都直接退出进程，避免带着残缺的状态对外提供服务。
func MustConnect(c DatabaseConf, models ...any) *gorm.DB {
	dsn := parseDSN(c.DataSource)
	createDatabaseIfAbsent(dsn)

	db, err := gorm.Open(gormmysql.Open(dsn.FormatDSN()), &gorm.Config{
		Logger: newLogger(c.SlowThreshold),
	})
	if err != nil {
		logx.Must(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logx.Must(err)
	}
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)
	sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(c.ConnMaxLifetime)

	if len(models) > 0 {
		logx.Must(db.AutoMigrate(models...))
	}
	return db
}

// maxOffset 是 OFFSET 的上限。再大的偏移量查不出任何记录，只会在大表上空转，还会让乘法溢出。
const maxOffset int64 = math.MaxInt32

// Pagination 把页码换算成 OFFSET / LIMIT，并对越界值兜底：page 最小为 1，pageSize 限制在 [1, max]。
// 超过 maxOffset 的页码按 maxOffset 处理，查出来是空列表，不会溢出成一个小的偏移量。
func Pagination(page, pageSize, max int64) (offset, limit int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > max {
		pageSize = max
	}
	// page 是请求方传来的，可以大到 MaxInt64，先除后乘避免溢出
	if page-1 > maxOffset/pageSize {
		return int(maxOffset), int(pageSize)
	}
	return int((page - 1) * pageSize), int(pageSize)
}

// WithNamedLock 在 MySQL 命名锁的保护下执行 fn，用来让多个服务实例同时启动时只有一个在初始化数据。
// 锁属于获取它的那条连接，连接断开时自动释放，所以 fn 出错或者进程退出都不会把锁留在手上。
// name 是锁的名字，wait 是等锁的最长时间，等到超时返回服务器内部错误。
func WithNamedLock(db *gorm.DB, name string, wait time.Duration, fn func() error) error {
	return db.Connection(func(conn *gorm.DB) error {
		// GET_LOCK 拿到锁返回 1，等待超时返回 0
		var got sql.NullInt64
		if err := conn.Raw("SELECT GET_LOCK(?, ?)", name, int(wait.Seconds())).Scan(&got).Error; err != nil {
			return errorx.Wrap(err)
		}
		if !got.Valid || got.Int64 != 1 {
			return errorx.Newf(errorx.CodeServerError, "等待数据库锁 %s 超时", name)
		}
		defer conn.Exec("SELECT RELEASE_LOCK(?)", name)
		return fn()
	})
}

var databaseNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

// createDatabaseIfAbsent 用不带库名的连接执行 CREATE DATABASE IF NOT EXISTS，新环境不用手工建库。
// 排序规则与 deploy/docker-compose.yml 里 MySQL 的 collation-server 保持一致。
func createDatabaseIfAbsent(dsn *gosqlmysql.Config) {
	if !databaseNamePattern.MatchString(dsn.DBName) {
		logx.Must(fmt.Errorf("invalid database name %q in DataSource", dsn.DBName))
	}

	admin := *dsn
	admin.DBName = ""
	admin.Params = maps.Clone(dsn.Params)

	db, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		logx.Must(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = db.ExecContext(ctx,
		"CREATE DATABASE IF NOT EXISTS `"+dsn.DBName+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci")
	if err != nil {
		logx.Must(err)
	}
}

// parseDSN 解析 DSN 并补上必要参数，用户显式写了的参数不会被改写。
func parseDSN(raw string) *gosqlmysql.Config {
	dsn, err := gosqlmysql.ParseDSN(raw)
	if err != nil {
		logx.Must(fmt.Errorf("invalid DataSource: %w", err))
	}
	if dsn.Params == nil {
		dsn.Params = map[string]string{}
	}
	setDefault := func(key, value string) {
		if _, ok := dsn.Params[key]; !ok {
			dsn.Params[key] = value
		}
	}
	setDefault("charset", "utf8mb4")
	// tls=preferred：服务端支持 TLS 就走加密连接，不校验自签证书。
	// MySQL 8+ 默认的 caching_sha2_password 在非加密连接上首次认证需要额外配置，走 TLS 可以直接通过。
	setDefault("tls", "preferred")
	dsn.ParseTime = true
	dsn.Loc = time.Local
	return dsn
}

// gormLogger 把 GORM 的日志接到 go-zero 的 logc 上，这样 SQL 日志能带上请求的 trace 信息。
type gormLogger struct {
	slowThreshold time.Duration
}

func newLogger(slowThreshold time.Duration) *gormLogger {
	return &gormLogger{slowThreshold: slowThreshold}
}

// LogMode 返回自身：日志级别由 go-zero 的日志配置统一控制。
func (l *gormLogger) LogMode(gormlogger.LogLevel) gormlogger.Interface {
	return l
}

func (l *gormLogger) Info(ctx context.Context, msg string, args ...any) {
	logc.Infof(ctx, "[gorm] "+msg, args...)
}

func (l *gormLogger) Warn(ctx context.Context, msg string, args ...any) {
	logc.Infof(ctx, "[gorm] warn: "+msg, args...)
}

func (l *gormLogger) Error(ctx context.Context, msg string, args ...any) {
	logc.Errorf(ctx, "[gorm] "+msg, args...)
}

// Trace 是每条 SQL 执行完后的回调：出错记 Error，超过阈值记慢 SQL，其余不打日志。
// 查不到记录（ErrRecordNotFound）是正常的业务分支，不算错误。
func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	if err != nil && !errors.Is(err, gormlogger.ErrRecordNotFound) {
		sqlText, rows := fc()
		logc.Errorf(ctx, "[gorm] %s | %d rows | sql: %s | err: %v", elapsed, rows, sqlText, err)
		return
	}
	if l.slowThreshold > 0 && elapsed > l.slowThreshold {
		sqlText, rows := fc()
		logc.Slowf(ctx, "[gorm] slow sql | %s | %d rows | sql: %s", elapsed, rows, sqlText)
	}
}

// IsDuplicateKey 判断是否是唯一索引冲突（MySQL 错误码 1062）。
// 先查后插挡不住并发，插入时遇到这个错误应该按"记录已存在"处理。
func IsDuplicateKey(err error) bool {
	var mysqlErr *gosqlmysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

// IsLockContention 判断是否是死锁（1213）或锁等待超时（1205）。
// 并发修改同几行数据时会出现，不算服务器故障，调用方重试一般就能成功。
func IsLockContention(err error) bool {
	var mysqlErr *gosqlmysql.MySQLError
	return errors.As(err, &mysqlErr) && (mysqlErr.Number == 1213 || mysqlErr.Number == 1205)
}
