package oplog

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
)

// Sink 把一批日志持久化。admin-api 里由 system.rpc 提供。
type Sink interface {
	Write(ctx context.Context, entries []*Entry) error
}

const (
	// queueSize 是内存里最多攒多少条。满了之后新来的直接丢掉：记日志不能拖慢、更不能堵住业务请求
	queueSize = 1024
	// flushInterval 是最多隔多久发一批
	flushInterval = time.Second
	// maxBatch 是一批最多多少条，攒够就发
	maxBatch = 100
	// sendTimeout 是发一批最多等多久
	sendTimeout = 5 * time.Second
)

// Recorder 把日志攒成一批交给 Sink，发送在后台进行。
// 队列满了或者发送失败都只丢弃并记一条错误日志，不会重试：日志不值得为它让业务请求付出代价。
type Recorder struct {
	sink     Sink
	entries  chan *Entry
	done     chan struct{}
	exited   chan struct{}
	interval time.Duration
	maxBatch int
	closed   atomic.Bool
	dropped  atomic.Int64
}

// NewRecorder 创建日志收集器，并启动后台的发送协程。sink 为 nil 时什么都不做，方便测试和不需要日志的场景。
func NewRecorder(sink Sink) *Recorder {
	return newRecorder(sink, queueSize, flushInterval, maxBatch)
}

func newRecorder(sink Sink, queue int, interval time.Duration, maxBatch int) *Recorder {
	r := &Recorder{
		sink:     sink,
		entries:  make(chan *Entry, queue),
		done:     make(chan struct{}),
		exited:   make(chan struct{}),
		interval: interval,
		maxBatch: maxBatch,
	}
	if sink != nil {
		go r.run()
	} else {
		close(r.exited)
	}
	return r
}

// Record 把一条日志交给后台发送。队列满了或者已经关闭时直接丢弃，永远不会阻塞。
func (r *Recorder) Record(entry *Entry) {
	if r.sink == nil || r.closed.Load() {
		return
	}
	select {
	case r.entries <- entry:
	default:
		r.dropped.Add(1)
		logc.Error(context.Background(), "operation log queue is full, entry dropped:",
			entry.Method, entry.Path)
	}
}

func (r *Recorder) run() {
	defer close(r.exited)

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	batch := make([]*Entry, 0, r.maxBatch)
	flush := func() {
		if len(batch) > 0 {
			r.send(batch)
			batch = batch[:0]
		}
	}
	collect := func(entry *Entry) {
		batch = append(batch, entry)
		if len(batch) >= r.maxBatch {
			flush()
		}
	}

	for {
		select {
		case entry := <-r.entries:
			collect(entry)
		case <-ticker.C:
			flush()
		case <-r.done:
			// 不再有新的日志进来，把队列里剩下的全部发出去
			for {
				select {
				case entry := <-r.entries:
					collect(entry)
				default:
					flush()
					return
				}
			}
		}
	}
}

func (r *Recorder) send(batch []*Entry) {
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	if err := r.sink.Write(ctx, batch); err != nil {
		logc.Errorf(ctx, "write operation logs failed, %d entries dropped: %v", len(batch), err)
	}
}

// Close 不再接收新的日志，把内存里的全部发出去，最多等 ctx 这么久。
// 在服务已经停下、不会再有请求进来之后调用，否则那之后产生的日志会丢。
func (r *Recorder) Close(ctx context.Context) error {
	if r.closed.Swap(true) {
		return nil
	}
	close(r.done)
	select {
	case <-r.exited:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
