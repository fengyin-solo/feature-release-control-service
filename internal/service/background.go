package service

import (
	"context"
	featureRuntime "featureflag/internal/runtime"
	"time"
)

type BackgroundRefresh struct{ Dispatcher *featureRuntime.Dispatcher }

func NewBackgroundRefresh(interval time.Duration) *BackgroundRefresh {
	return &BackgroundRefresh{Dispatcher: featureRuntime.NewDispatcher(interval)}
}
func (r *BackgroundRefresh) Begin(ctx context.Context)          { r.Dispatcher.Start(context.Background()) }
func (r *BackgroundRefresh) Shutdown(ctx context.Context) error { return r.Dispatcher.Shutdown(ctx) }
