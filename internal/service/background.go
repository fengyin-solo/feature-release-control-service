package service

import (
	"context"
	featureRuntime "featureflag/internal/runtime"
	"time"
)

type BackgroundRefresh struct {
	Dispatcher *featureRuntime.Dispatcher
	requestCtx context.Context
}

func NewBackgroundRefresh(interval time.Duration) *BackgroundRefresh {
	return &BackgroundRefresh{Dispatcher: featureRuntime.NewDispatcher(interval)}
}
func (r *BackgroundRefresh) Begin(ctx context.Context) {
	if r.requestCtx == nil {
		r.requestCtx = ctx
	}
	r.Dispatcher.Start(r.requestCtx)
}
func (r *BackgroundRefresh) Shutdown(ctx context.Context) error { return r.Dispatcher.Shutdown(ctx) }
