package service

import (
	"context"
	"log/slog"
	"time"
)

// contentModerationInitialQueueCapacity is the starting depth of the worker
// queue. The queue grows on demand up to the configured QueueSize, so a service
// that never sees a burst does not reserve the whole configured depth.
const contentModerationInitialQueueCapacity = 64

// asyncQueueOf returns the current worker queue without allocating it. Callers
// that only inspect len/cap (status, logging) use this so reading the queue
// never forces the backing array into existence.
func (s *ContentModerationService) asyncQueueOf() chan *contentModerationTask {
	if s == nil {
		return nil
	}
	s.asyncQueueMu.RLock()
	queue := s.asyncQueue
	s.asyncQueueMu.RUnlock()
	return queue
}

// queueDropThreshold reports how many pending tasks the configuration allows.
// This is the threshold the enqueue paths have always compared len() against.
func queueDropThreshold(cfg *ContentModerationConfig) int {
	threshold := defaultContentModerationQueueSize
	if cfg != nil && cfg.QueueSize > 0 {
		threshold = cfg.QueueSize
	}
	if threshold > maxContentModerationQueueSize {
		threshold = maxContentModerationQueueSize
	}
	if threshold < 1 {
		threshold = 1
	}
	return threshold
}

// wakeWorkersLocked broadcasts to every waiting worker that the queue object
// changed (grown or replaced). Closing the channel wakes all current waiters;
// a fresh channel is installed for the next round. Callers must hold
// asyncQueueMu for writing.
func (s *ContentModerationService) wakeWorkersLocked() {
	if s.asyncWake == nil {
		s.asyncWake = make(chan struct{})
		return
	}
	close(s.asyncWake)
	s.asyncWake = make(chan struct{})
}

// growAsyncQueueLocked doubles the channel capacity, capped at the configured
// drop threshold, and moves the pending tasks across. Callers must hold
// asyncQueueMu for writing.
func (s *ContentModerationService) growAsyncQueueLocked(threshold int) {
	current := s.asyncQueue
	next := cap(current) * 2
	if next < contentModerationInitialQueueCapacity {
		next = contentModerationInitialQueueCapacity
	}
	if next > threshold {
		next = threshold
	}
	if next <= cap(current) {
		return
	}
	grown := make(chan *contentModerationTask, next)
	for {
		select {
		case task := <-current:
			grown <- task
		default:
			s.asyncQueue = grown
			s.wakeWorkersLocked()
			return
		}
	}
}

// queueDisabled reports whether this service can never accept asynchronous
// work. A zero-value ContentModerationService has no queue and no lazy flag, so
// enqueues are ignored exactly as they were before the queue became lazy: no
// warning, no drop counter.
func (s *ContentModerationService) queueDisabled() bool {
	if s == nil {
		return true
	}
	s.asyncQueueMu.RLock()
	defer s.asyncQueueMu.RUnlock()
	return s.stopped.Load() || (s.asyncQueue == nil && !s.asyncQueueLazy)
}

// enqueueTask appends one task when the queue is below the configured threshold.
// A zero-value ContentModerationService keeps the historical behaviour of
// silently ignoring enqueues (its channel was never initialised); services built
// by NewContentModerationService allocate their channel on first use and grow it
// on demand.
func (s *ContentModerationService) enqueueTask(cfg *ContentModerationConfig, task *contentModerationTask) (bool, int) {
	if s == nil {
		return false, 0
	}
	threshold := queueDropThreshold(cfg)
	s.asyncQueueMu.Lock()
	defer s.asyncQueueMu.Unlock()
	if s.stopped.Load() {
		return false, threshold
	}
	if s.asyncQueue == nil {
		if !s.asyncQueueLazy {
			return false, threshold
		}
		initial := contentModerationInitialQueueCapacity
		if initial > threshold {
			initial = threshold
		}
		s.asyncQueue = make(chan *contentModerationTask, initial)
		s.wakeWorkersLocked()
	}
	if len(s.asyncQueue) >= threshold {
		return false, threshold
	}
	if len(s.asyncQueue) >= cap(s.asyncQueue) {
		s.growAsyncQueueLocked(threshold)
	}
	select {
	case s.asyncQueue <- task:
		return true, threshold
	default:
		return false, threshold
	}
}

func (s *ContentModerationService) enqueueAsync(input ContentModerationCheckInput, cfg *ContentModerationConfig, content ContentModerationInput, hashText string) {
	if s.queueDisabled() {
		return
	}
	task := &contentModerationTask{
		input:      input,
		content:    content,
		inputHash:  hashText,
		enqueuedAt: time.Now(),
	}
	accepted, queueSize := s.enqueueTask(cfg, task)
	if accepted {
		s.asyncEnqueued.Add(1)
		return
	}
	slog.Warn("content_moderation.async_queue_full", "user_id", input.UserID, "endpoint", input.Endpoint, "queue_size", queueSize)
	s.asyncDropped.Add(1)
}

func (s *ContentModerationService) enqueueRecord(input ContentModerationCheckInput, cfg *ContentModerationConfig, log *ContentModerationLog, inputHash string, recordHash bool, applySideEffects bool) {
	if log == nil {
		return
	}
	if s.queueDisabled() {
		s.persistRejectedRecord(cfg, log, inputHash, recordHash, applySideEffects)
		return
	}
	accepted, queueSize := s.enqueueTask(cfg, &contentModerationTask{
		input:            input,
		inputHash:        inputHash,
		log:              log,
		config:           cloneContentModerationConfig(cfg),
		recordHash:       recordHash,
		applySideEffects: applySideEffects,
		enqueuedAt:       time.Now(),
	})
	if accepted {
		s.asyncEnqueued.Add(1)
		return
	}
	slog.Warn("content_moderation.record_queue_full",
		"user_id", input.UserID,
		"endpoint", input.Endpoint,
		"action", log.Action,
		"queue_size", queueSize)
	s.asyncDropped.Add(1)
	s.persistRejectedRecord(cfg, log, inputHash, recordHash, applySideEffects)
}

// A rejected request still needs an evidence write when the async queue cannot accept it.
func (s *ContentModerationService) persistRejectedRecord(cfg *ContentModerationConfig, log *ContentModerationLog, inputHash string, recordHash, applySideEffects bool) {
	switch log.Action {
	case ContentModerationActionBlock, ContentModerationActionKeywordBlock, ContentModerationActionHashBlock:
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		s.persistContentModerationLog(ctx, cfg, log, inputHash, recordHash, applySideEffects)
	}
}

func (s *ContentModerationService) worker(workerCtx context.Context, id int) {
	defer s.workerWG.Done()
	for {
		task, ok := s.dequeueAsyncTask(workerCtx, 0)
		if !ok {
			if workerCtx.Err() != nil {
				return
			}
			continue
		}
		if task == nil {
			continue
		}
		ctx, cancel := context.WithTimeout(workerCtx, maxContentModerationTimeoutMS*time.Millisecond+10*time.Second)
		runtimeSnapshot, err := s.loadRuntimeSnapshot(ctx)
		if err != nil || runtimeSnapshot == nil || runtimeSnapshot.config == nil {
			cancel()
			s.asyncErrors.Add(1)
			continue
		}
		cfg := runtimeSnapshot.config.effectiveEngine(runtimeSnapshot.config.Engine)
		func() {
			defer cancel()
			defer func() {
				if r := recover(); r != nil {
					slog.Error("content_moderation.worker_panic", "worker_id", id, "recover", r)
				}
			}()
			if task.log != nil {
				s.asyncActive.Add(1)
				defer s.asyncActive.Add(-1)
				queueDelay := int(time.Since(task.enqueuedAt).Milliseconds())
				task.log.QueueDelayMS = &queueDelay
				taskCfg := task.config
				if taskCfg == nil {
					taskCfg = cfg
				}
				s.persistContentModerationLog(ctx, taskCfg, task.log, task.inputHash, task.recordHash, task.applySideEffects)
				s.asyncProcessed.Add(1)
				return
			}
			if runtimeSnapshot.isAccountExcluded(task.input.AccountID) {
				return
			}
			if !cfg.Enabled || cfg.Mode == ContentModerationModeOff || len(cfg.apiKeys()) == 0 {
				return
			}
			if !runtimeSnapshot.includesGroup(task.input.GroupID) {
				return
			}
			if !runtimeSnapshot.includesModel(task.input.Model) {
				return
			}
			s.asyncActive.Add(1)
			defer s.asyncActive.Add(-1)
			queueDelay := int(time.Since(task.enqueuedAt).Milliseconds())
			_ = s.checkSync(ctx, task.input, cfg, task.content, task.inputHash, &queueDelay, false)
			s.asyncProcessed.Add(1)
		}()
	}
}

func (s *ContentModerationService) dequeueAsyncTask(ctx context.Context, idleWait time.Duration) (*contentModerationTask, bool) {
	var timeout <-chan time.Time
	if idleWait > 0 {
		timer := time.NewTimer(idleWait)
		defer timer.Stop()
		timeout = timer.C
	}
	for ctx.Err() == nil {
		s.asyncQueueMu.RLock()
		queue, wake := s.asyncQueue, s.asyncWake
		s.asyncQueueMu.RUnlock()
		select {
		case task := <-queue:
			return task, true
		case <-wake:
		case <-ctx.Done():
			return nil, false
		case <-timeout:
			return nil, false
		}
	}
	return nil, false
}
