package execution

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/haihhhhh/ht_server_frame/internal/requestlog"
)

type domain[T any] struct {
	key   string
	queue chan request[T]
	bytes int64 // 由 Executor.mu 保护
	err   error // 由 Executor.mu 保护
}
type scopeKey struct{}
type scope struct {
	executor any
	key      string
	parent   *scope
}

func (e *Executor[T]) run(d *domain[T]) {
	defer e.wg.Done()
	domainCtx := context.WithValue(e.ctx, scopeKey{}, &scope{
		executor: e,
		key:      d.key,
	})
	initCtx, cancel := context.WithTimeout(domainCtx, e.opts.InitTimeout)
	var state T
	_, initErr := e.guarded(initCtx, func() (any, error) {
		var err error
		state, err = e.opts.Init(initCtx, d.key)
		return nil, err
	})
	if initErr == nil {
		initErr = initCtx.Err()
	}
	cancel()
	if initErr != nil {
		e.failed.Add(1)
		e.failDomain(d, fmt.Errorf("execution: initialization failed: %w", initErr))
	}
	var ticks <-chan time.Time
	if e.opts.Update != nil && initErr == nil {
		ticker := time.NewTicker(e.opts.UpdateInterval)
		defer ticker.Stop()
		ticks = ticker.C // 定时器合并时钟事件，不为每次触发创建 goroutine
	}
	for {
		select {
		case job, ok := <-d.queue:
			if !ok {
				return
			}
			result := e.executeRequest(d, state, job)
			e.finished.Add(1)
			if job.reply != nil {
				job.reply <- result
			}
		case scheduled := <-ticks:
			e.mu.Lock()
			enabled := !e.stopping && d.err == nil
			e.mu.Unlock()
			if !enabled {
				ticks = nil
				continue
			}
			e.runUpdate(domainCtx, d, state, scheduled)
		}
	}
}

func (executor *Executor[T]) executeRequest(d *domain[T], state T, job request[T]) result {
	executor.mu.Lock()
	d.bytes -= job.bytes
	out := result{err: d.err}
	executor.mu.Unlock()
	observeDuration(&executor.queueWaitTotal, &executor.queueWaitMax, time.Since(job.queuedAt))

	ctx, cancel := context.WithCancel(job.ctx)
	unlink := context.AfterFunc(executor.ctx, cancel)
	if executor.ctx.Err() != nil {
		cancel()
	}
	parent, _ := job.ctx.Value(scopeKey{}).(*scope)
	ctx = context.WithValue(ctx, scopeKey{}, &scope{executor, d.key, parent})
	if out.err == nil {
		out.err = ctx.Err()
	}
	if out.err == nil {
		executor.executed.Add(1)
		started := time.Now()
		executor.inflight.Add(1)
		out.value, out.err = executor.guarded(ctx, func() (any, error) {
			return job.fn(ctx, state)
		})
		observeDuration(&executor.executionTotal, &executor.executionMax, time.Since(started))
		executor.inflight.Add(-1)
		if errors.Is(out.err, ErrFaulted) {
			executor.failDomain(d, ErrFaulted)
		}
	} else {
		executor.skipped.Add(1)
	}
	unlink()
	cancel()
	if out.err != nil {
		executor.failed.Add(1)
	}
	return out
}

func (executor *Executor[T]) runUpdate(ctx context.Context, d *domain[T], state T, scheduled time.Time) {
	executor.updates.Add(1)
	delay := int64(time.Since(scheduled))
	for old := executor.updateDelay.Load(); delay > old; old = executor.updateDelay.Load() {
		if executor.updateDelay.CompareAndSwap(old, delay) {
			break
		}
	}
	executor.inflight.Add(1)
	_, err := executor.guarded(ctx, func() (any, error) {
		return nil, executor.opts.Update(ctx, state)
	})
	executor.inflight.Add(-1)
	if err != nil {
		executor.failed.Add(1)
	}
	if errors.Is(err, ErrFaulted) {
		executor.failDomain(d, ErrFaulted)
	}
}

func (executor *Executor[T]) guarded(ctx context.Context, fn func() (any, error)) (value any, err error) {
	defer func() {
		if recover() != nil {
			requestlog.Panic(ctx, "execution")
			executor.panics.Add(1)
			err = ErrFaulted // 不包含可能泄露敏感信息的 panic 数据
		}
	}()
	return fn()
}

func (executor *Executor[T]) failDomain(d *domain[T], err error) {
	executor.mu.Lock()
	d.err = err
	executor.mu.Unlock()
}

// 耗时累计达到上限后保持最大值，避免长时间运行后溢出回绕。
func observeDuration(total, maximum *atomic.Int64, duration time.Duration) {
	n := int64(duration)
	if n < 0 {
		return
	}
	const maxInt64 = int64(1<<63 - 1)
	for old := total.Load(); ; old = total.Load() {
		next := maxInt64
		if n <= maxInt64-old {
			next = old + n
		}
		if total.CompareAndSwap(old, next) {
			break
		}
	}
	for old := maximum.Load(); n > old; old = maximum.Load() {
		if maximum.CompareAndSwap(old, n) {
			break
		}
	}
}
