package report

import "context"

type managedExecutionKey struct{}

// WithManagedExecution закрепляет публикацию за внешним executor в пределах вызова.
func WithManagedExecution(ctx context.Context) context.Context {
	return context.WithValue(ctx, managedExecutionKey{}, true)
}

func IsManagedExecution(ctx context.Context) bool {
	managed, _ := ctx.Value(managedExecutionKey{}).(bool)
	return managed
}

// ExecutionExtras принадлежит одному синхронному вызову Execute.
// Дополнительные отчёты рассчитываются и публикуются внешним владельцем транзакции.
type ExecutionExtras struct {
	Dividend *DivDispersionReportConfig
}

type executionExtrasKey struct{}

func WithExecutionExtras(ctx context.Context) (context.Context, *ExecutionExtras) {
	extras := &ExecutionExtras{}
	return context.WithValue(ctx, executionExtrasKey{}, extras), extras
}

func SetDividendReport(ctx context.Context, config *DivDispersionReportConfig) {
	if extras, ok := ctx.Value(executionExtrasKey{}).(*ExecutionExtras); ok {
		extras.Dividend = config
	}
}
