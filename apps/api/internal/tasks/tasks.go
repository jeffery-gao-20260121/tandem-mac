package tasks

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/mspbots/tandem/apps/api/internal/services"
)

type task struct {
	name     string
	schedule string
	level    slog.Level
	run      func(*services.Services, context.Context) (bool, error)
}

var prices = task{"prices", "*/10 * * * *", slog.LevelDebug, (*services.Services).RefreshPrices}

var tasks = []task{
	{"cleanup", "10 3 * * *", slog.LevelInfo, (*services.Services).Cleanup},
	{"silence", "10 9 * * *", slog.LevelInfo, (*services.Services).DetectSilence},
	{"attribution", "* * * * *", slog.LevelDebug, (*services.Services).Reattribute},
	prices,
}

type logger struct {
	log *slog.Logger
}

func (l logger) Info(message string, pairs ...any) {
	l.log.Debug(message, pairs...)
}

func (l logger) Error(err error, message string, pairs ...any) {
	l.log.Error(message, append(pairs, "error", err)...)
}

func Start(ctx context.Context, s *services.Services, log *slog.Logger) (*cron.Cron, error) {
	adapter := logger{log: log}
	scheduler := cron.New(cron.WithLogger(adapter), cron.WithChain(cron.Recover(adapter), cron.SkipIfStillRunning(adapter)))
	for _, t := range tasks {
		if _, err := scheduler.AddFunc(t.schedule, func() { execute(ctx, s, t, log) }); err != nil {
			return nil, fmt.Errorf("schedule the task %s: %w", t.name, err)
		}
	}
	go execute(ctx, s, prices, log)
	scheduler.Start()
	return scheduler, nil
}

func Run(ctx context.Context, s *services.Services, name string) (bool, error) {
	for _, t := range tasks {
		if t.name == name {
			return t.run(s, ctx)
		}
	}
	return false, fmt.Errorf("unknown task %q, use cleanup, silence, attribution or prices", name)
}

func execute(ctx context.Context, s *services.Services, t task, log *slog.Logger) {
	started := time.Now()
	ran, err := t.run(s, ctx)
	switch {
	case err != nil:
		log.ErrorContext(ctx, "task failed", "task", t.name, "error", err)
	case !ran:
		log.Log(ctx, t.level, "task skipped, another process holds its lock", "task", t.name)
	default:
		log.Log(ctx, t.level, "task finished", "task", t.name, "duration", time.Since(started).Milliseconds())
	}
}
