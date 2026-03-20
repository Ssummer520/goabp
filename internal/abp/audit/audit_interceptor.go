package audit

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

type AuditInterceptor struct {
	store  AuditStore
	logger *zap.Logger
	scope  *AuditScope
	mu     sync.RWMutex
}

func NewAuditInterceptor(store AuditStore, logger *zap.Logger) *AuditInterceptor {
	return &AuditInterceptor{
		store:  store,
		logger: logger,
	}
}

func (i *AuditInterceptor) SetScope(scope *AuditScope) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.scope = scope
}

func (i *AuditInterceptor) GetScope() *AuditScope {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.scope
}

func (i *AuditInterceptor) Disable() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.scope != nil {
		i.scope.IsEnabled = false
	}
}

func (i *AuditInterceptor) Enable() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.scope != nil {
		i.scope.IsEnabled = true
	}
}

func (i *AuditInterceptor) Start(operation string) *AuditOperation {
	return &AuditOperation{
		interceptor: i,
		startTime:   time.Now(),
		operation:   operation,
	}
}

type AuditOperation struct {
	interceptor *AuditInterceptor
	startTime   time.Time
	operation   string
	parameters  string
	returnValue string
	exceptions  string
}

func (op *AuditOperation) SetParameters(params string) *AuditOperation {
	op.parameters = params
	return op
}

func (op *AuditOperation) SetReturnValue(val string) *AuditOperation {
	op.returnValue = val
	return op
}

func (op *AuditOperation) SetException(err string) *AuditOperation {
	op.exceptions = err
	return op
}

func (op *AuditOperation) End(ctx context.Context) {
	if op.interceptor.store == nil || !op.interceptor.GetScope().IsEnabled {
		return
	}

	scope := op.interceptor.GetScope()
	info := &AuditInfo{
		ServiceName: op.operation,
		StartTime:   op.startTime,
		EndTime:     time.Now(),
		Duration:    time.Since(op.startTime),
		IPAddress:   scope.IPAddress,
		Browser:     scope.Browser,
		Parameters:  op.parameters,
		ReturnValue: op.returnValue,
		Exceptions:  op.exceptions,
		TenantId:    scope.TenantId,
		UserId:      scope.UserId,
		UserName:    scope.UserName,
	}

	log := info.ToAuditLog()
	if err := op.interceptor.store.Save(ctx, log); err != nil {
		op.interceptor.logger.Warn("failed to save audit log", zap.Error(err))
	}
}

func (i *AuditInterceptor) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, auditCtxKey{}, i)
}

func AuditFromContext(ctx context.Context) *AuditInterceptor {
	if v := ctx.Value(auditCtxKey{}); v != nil {
		return v.(*AuditInterceptor)
	}
	return nil
}

type auditCtxKey struct{}
