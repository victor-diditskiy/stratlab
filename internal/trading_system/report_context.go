package trading_system

import "github.com/victor-diditskiy/finam-downloader/internal/store"

// ReportMetricContext is the shared execution/report input snapshot.
type ReportMetricContext = store.MetricsContext

// ReportMetricProvenance records the origin or unavailability of canonical metrics.
type ReportMetricProvenance = store.MetricsProvenance
