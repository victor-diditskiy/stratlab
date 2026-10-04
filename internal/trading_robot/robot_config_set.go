package trading_robot

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type RobotConfigSource interface {
	Stat(name string) (fs.FileInfo, error)
	ReadDir(name string) ([]fs.DirEntry, error)
	ReadFile(name string) ([]byte, error)
}

type OSRobotConfigSource struct {
	readDir func(string) ([]fs.DirEntry, error)
}

func (OSRobotConfigSource) Stat(name string) (fs.FileInfo, error) {
	return os.Stat(name)
}

func (s OSRobotConfigSource) ReadDir(name string) ([]fs.DirEntry, error) {
	if s.readDir != nil {
		return s.readDir(name)
	}
	return os.ReadDir(name)
}

func (OSRobotConfigSource) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(name)
}

type RobotConfigLoader struct {
	source RobotConfigSource
}

func NewRobotConfigLoader(source RobotConfigSource) *RobotConfigLoader {
	return &RobotConfigLoader{source: source}
}

func NewOSRobotConfigLoader() *RobotConfigLoader {
	return NewRobotConfigLoader(OSRobotConfigSource{})
}

type RobotConfigSet struct {
	configs     []*RobotConfig
	diagnostics []RobotConfigDiagnostic
}

type RobotConfigDiagnostic struct {
	Reason    string
	Source    string
	AccountID string
	Name      string
}

const (
	RobotConfigDiagnosticForeignAccount     = "foreign_account"
	RobotConfigDiagnosticIdenticalDuplicate = "identical_duplicate"
	RobotConfigDiagnosticEmptySelected      = "empty_selected"
)

func (s RobotConfigSet) Len() int {
	return len(s.configs)
}

func (s RobotConfigSet) Configs() []*RobotConfig {
	configs := make([]*RobotConfig, 0, len(s.configs))
	for _, config := range s.configs {
		configs = append(configs, cloneRobotConfig(config))
	}
	return configs
}

func (s RobotConfigSet) Diagnostics() []RobotConfigDiagnostic {
	return append([]RobotConfigDiagnostic(nil), s.diagnostics...)
}

// RobotConfigLoadError сохраняет безопасную структурную диагностику до создания процесса.
type RobotConfigLoadError struct {
	Diagnostic RobotConfigDiagnostic
	Err        error
}

func (e *RobotConfigLoadError) Error() string { return e.Err.Error() }
func (e *RobotConfigLoadError) Unwrap() error { return e.Err }

func (l *RobotConfigLoader) Load(pattern, accountID string) (set RobotConfigSet, loadErr error) {
	diagnostic := RobotConfigDiagnostic{Reason: "source_error", Source: pattern}
	if types.ValidateAccountID(accountID) == nil {
		diagnostic.AccountID = accountID
	}
	defer func() {
		if loadErr == nil {
			return
		}
		var classified *RobotConfigLoadError
		if errors.As(loadErr, &classified) {
			detail := classified.Diagnostic
			detail.AccountID = diagnostic.AccountID
			loadErr = &RobotConfigLoadError{Diagnostic: detail, Err: classified.Err}
			return
		}
		loadErr = &RobotConfigLoadError{Diagnostic: diagnostic, Err: loadErr}
	}()
	if l == nil || l.source == nil {
		return RobotConfigSet{}, errors.New("robot config source is nil")
	}
	if err := types.ValidateAccountID(accountID); err != nil {
		diagnostic.Reason = "validation_error"
		return RobotConfigSet{}, err
	}

	baseDir, err := validateFlatGlob(pattern)
	if err != nil {
		return RobotConfigSet{}, err
	}
	info, err := l.source.Stat(baseDir)
	if err != nil {
		return RobotConfigSet{}, errors.Wrap(err, "robot config source directory is unavailable")
	}
	if !info.IsDir() {
		return RobotConfigSet{}, errors.Errorf("robot config source %q is not a directory", baseDir)
	}

	entries, err := l.source.ReadDir(baseDir)
	if err != nil {
		return RobotConfigSet{}, errors.Wrap(err, "failed to enumerate robot config directory")
	}
	basePattern := filepath.Base(pattern)
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		matched, matchErr := filepath.Match(basePattern, entry.Name())
		if matchErr != nil {
			return RobotConfigSet{}, errors.Wrap(matchErr, "invalid robot config glob")
		}
		if matched {
			paths = append(paths, filepath.Join(baseDir, entry.Name()))
		}
	}
	sort.Strings(paths)

	byIdentity := make(map[string]*RobotConfig, len(paths))
	sourceByIdentity := make(map[string]string, len(paths))
	diagnostics := make([]RobotConfigDiagnostic, 0)
	for _, path := range paths {
		diagnostic = RobotConfigDiagnostic{Reason: "source_error", Source: path, AccountID: accountID}
		config, err := l.readConfig(path)
		if err != nil {
			return RobotConfigSet{}, err
		}
		if config.AccountID != accountID {
			diagnostic := RobotConfigDiagnostic{
				Reason:    RobotConfigDiagnosticForeignAccount,
				Source:    path,
				AccountID: config.AccountID,
			}
			if types.ValidateName(config.Name) == nil {
				diagnostic.Name = config.Name
			}
			diagnostics = append(diagnostics, diagnostic)
			continue
		}
		diagnostic.Reason = "validation_error"
		if types.ValidateName(config.Name) == nil {
			diagnostic.Name = config.Name
		}
		if err := config.Validate(); err != nil {
			return RobotConfigSet{}, errors.Wrapf(err, "invalid robot config %q", path)
		}

		key := config.AccountID + "\x00" + config.Name
		if previous, ok := byIdentity[key]; ok {
			if !semanticallyEqualRobotConfigs(previous, config) {
				diagnostic.Reason = "config_conflict"
				return RobotConfigSet{}, errors.Errorf("conflicting robot config for account/name %q/%q in %q and %q", config.AccountID, config.Name, sourceByIdentity[key], path)
			}
			diagnostics = append(diagnostics, RobotConfigDiagnostic{
				Reason: RobotConfigDiagnosticIdenticalDuplicate, Source: path,
				AccountID: config.AccountID, Name: config.Name,
			})
			continue
		}
		byIdentity[key] = cloneRobotConfig(config)
		sourceByIdentity[key] = path
	}

	keys := make([]string, 0, len(byIdentity))
	for key := range byIdentity {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	configs := make([]*RobotConfig, 0, len(keys))
	for _, key := range keys {
		configs = append(configs, cloneRobotConfig(byIdentity[key]))
	}
	if len(configs) == 0 {
		diagnostics = append(diagnostics, RobotConfigDiagnostic{
			Reason: RobotConfigDiagnosticEmptySelected, Source: baseDir, AccountID: accountID,
		})
	}
	return RobotConfigSet{configs: configs, diagnostics: diagnostics}, nil
}

func (l *RobotConfigLoader) readConfig(path string) (*RobotConfig, error) {
	before, err := l.source.Stat(path)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to stat robot config %q", path)
	}
	if !before.Mode().IsRegular() {
		return nil, errors.Errorf("robot config %q is not a regular file", path)
	}
	data, err := l.source.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read robot config %q", path)
	}
	after, err := l.source.Stat(path)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to restat robot config %q", path)
	}
	if fileSnapshotChanged(before, after) {
		return nil, errors.Errorf("robot config %q changed while reading", path)
	}
	config, err := decodeRobotConfig(data)
	if err != nil {
		return nil, &RobotConfigLoadError{Diagnostic: RobotConfigDiagnostic{Reason: "validation_error", Source: path}, Err: errors.Wrapf(err, "invalid robot config %q", path)}
	}
	return config, nil
}

func validateFlatGlob(pattern string) (string, error) {
	if pattern == "" {
		return "", errors.New("robot config glob is empty")
	}
	baseDir := filepath.Dir(pattern)
	basePattern := filepath.Base(pattern)
	if strings.ContainsAny(baseDir, "*?[") || strings.ContainsAny(basePattern, string(filepath.Separator)) {
		return "", errors.Errorf("robot config glob %q must use one fixed base directory", pattern)
	}
	if _, err := filepath.Match(basePattern, "probe.yaml"); err != nil {
		return "", errors.Wrap(err, "invalid robot config glob")
	}
	return baseDir, nil
}

func fileSnapshotChanged(before, after fs.FileInfo) bool {
	return before.Name() != after.Name() || before.Size() != after.Size() || before.Mode() != after.Mode() || !before.ModTime().Equal(after.ModTime())
}

func semanticallyEqualRobotConfigs(left, right *RobotConfig) bool {
	l := cloneRobotConfig(left)
	r := cloneRobotConfig(right)
	l.Exchange = l.DefaultExchange()
	r.Exchange = r.DefaultExchange()
	return reflect.DeepEqual(l, r)
}

func cloneRobotConfig(config *RobotConfig) *RobotConfig {
	if config == nil {
		return nil
	}
	clone := *config
	if config.Config == nil {
		return &clone
	}

	strategy := *config.Config
	strategy.IdempotencyKey = append([]string(nil), config.Config.IdempotencyKey...)
	strategy.Label = cloneString(config.Config.Label)
	strategy.DateFrom = cloneTime(config.Config.DateFrom)
	strategy.DateTo = cloneTime(config.Config.DateTo)
	strategy.TakeProfit = cloneFloat(config.Config.TakeProfit)
	strategy.StopLoss = cloneFloat(config.Config.StopLoss)
	clone.Config = &strategy
	return &clone
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneFloat(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
