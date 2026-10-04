package trading_robot

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestT63_AC_CONF_006_Contract(t *testing.T) {
	expectedNames := map[string]string{
		"futures_universal_classic_630-870-871-605.yaml":   "cny-fuc-630/870/871/605",
		"futures_universal_classic_600-930-931-690.yaml":   "cny-fuc-600/930/931/690",
		"futures_universal_classic_615-930-931-750.yaml":   "cny-fuc-615/930/931/750",
		"futures_universal_classic_605-810-811-630.yaml":   "cny-fuc-605-810-811-630",
		"futures_universal_classic_660-870-871-690.yaml":   "cny-fuc-660/870/871/690",
		"futures_universal_classic_615-1050-1051-605.yaml": "cny-fuc-615/1050/1051/605",
		"futures_universal_classic_615-930-931-660.yaml":   "cny-fuc-615/930/931/660",
		"futures_universal_classic_630-1050-1051-605.yaml": "cny-fuc-630/1050/1051/605",
		"futures_universal_classic_705-870-871-690.yaml":   "cny-fuc-705/870/871/690",
		"futures_universal_classic_615-930-931-690.yaml":   "cny-fuc-615/930/931/690",
	}

	set, err := NewOSRobotConfigLoader().Load(filepath.Join("..", "..", "config", "robot", "*.yaml"), "1993176")
	require.NoError(t, err)
	require.Equal(t, len(expectedNames), set.Len())
	for _, config := range set.Configs() {
		require.Contains(t, expectedNames, configFilename(expectedNames, config.Name))
		require.Equal(t, "1993176", config.AccountID)
	}

	readme, err := os.ReadFile(filepath.Join("..", "..", "config", "robot", "README.md"))
	require.NoError(t, err)
	require.Contains(t, string(readme), "account_id")
	require.Contains(t, string(readme), "обязательная строка")

	_, err = LoadRobotConfig(writeTemp(t, strings.Replace(validRobotConfigYAML, "account_id: \"00123\"\n", "", 1)))
	require.Error(t, err)
	_, err = LoadRobotConfig(writeTemp(t, strings.Replace(validRobotConfigYAML, "account_id: \"00123\"", "account_id: 1993176", 1)))
	require.Error(t, err)
}

func TestT63ConfigSnapshot(t *testing.T) {
	t.Run("source outcomes are distinct", func(t *testing.T) {
		dir := t.TempDir()
		set, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.NoError(t, err)
		require.Zero(t, set.Len())

		_, err = NewOSRobotConfigLoader().Load(filepath.Join(dir, "missing", "*.yaml"), "A")
		require.Error(t, err)
		_, err = NewOSRobotConfigLoader().Load(filepath.Join(dir, "[", "*.yaml"), "A")
		require.Error(t, err)
	})

	t.Run("foreign config is skipped only after trustworthy account", func(t *testing.T) {
		dir := t.TempDir()
		writeRobotYAML(t, dir, "foreign.yaml", robotYAML("B", "foreign", "finam", 100))
		writeRobotYAML(t, dir, "own.yaml", robotYAML("A", "own", "finam", 100))
		set, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.NoError(t, err)
		require.Len(t, set.Configs(), 1)
		require.Equal(t, "own", set.Configs()[0].Name)

		invalid := strings.Replace(robotYAML("B", "bad", "finam", 100), "account_id: \"B\"", "account_id: 42", 1)
		writeRobotYAML(t, dir, "invalid-account.yaml", invalid)
		_, err = NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.Error(t, err)
	})

	t.Run("semantic duplicates collapse and conflicts fail in either order", func(t *testing.T) {
		for _, names := range [][]string{{"implicit.yaml", "explicit.yaml"}, {"explicit.yaml", "implicit.yaml"}} {
			dir := t.TempDir()
			writeRobotYAML(t, dir, names[0], robotYAML("A", "same", "", 100))
			writeRobotYAML(t, dir, names[1], robotYAML("A", "same", "finam", 100))
			set, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
			require.NoError(t, err)
			require.Equal(t, 1, set.Len())
		}

		for _, capitals := range [][]int{{100, 200}, {200, 100}} {
			dir := t.TempDir()
			writeRobotYAML(t, dir, "a.yaml", robotYAML("A", "same", "finam", capitals[0]))
			writeRobotYAML(t, dir, "b.yaml", robotYAML("A", "same", "finam", capitals[1]))
			_, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
			require.Error(t, err)
		}
	})

	t.Run("returned snapshot is independent from source and caller mutation", func(t *testing.T) {
		dir := t.TempDir()
		path := writeRobotYAML(t, dir, "robot.yaml", robotYAML("A", "before", "finam", 100))
		set, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.NoError(t, err)

		require.NoError(t, os.WriteFile(path, []byte(robotYAML("A", "after", "finam", 200)), 0o600))
		first := set.Configs()
		first[0].Name = "caller-mutated"
		require.Equal(t, "before", set.Configs()[0].Name)
		require.Equal(t, float64(100), set.Configs()[0].Config.StartCapital)
	})

	t.Run("change during read fails", func(t *testing.T) {
		dir := t.TempDir()
		path := writeRobotYAML(t, dir, "robot.yaml", robotYAML("A", "robot", "finam", 100))
		source := &changedOnRestatSource{OSRobotConfigSource: OSRobotConfigSource{}, target: path}
		_, err := NewRobotConfigLoader(source).Load(filepath.Join(dir, "*.yaml"), "A")
		require.ErrorContains(t, err, "changed while reading")
	})

	t.Run("strategy validation is pure and required", func(t *testing.T) {
		dir := t.TempDir()
		unknown := strings.Replace(robotYAML("A", "robot", "finam", 100), "FuturesUniversalClassic", "Unknown", 1)
		writeRobotYAML(t, dir, "unknown.yaml", unknown)
		_, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.ErrorContains(t, err, "unsupported")
	})
}

func TestT63ConfigEnumerationAndDiagnostics(t *testing.T) {
	t.Run("read directory failure after stat is propagated", func(t *testing.T) {
		dir := t.TempDir()
		readErr := fmt.Errorf("enumeration unavailable")
		source := OSRobotConfigSource{readDir: func(string) ([]fs.DirEntry, error) {
			return nil, readErr
		}}
		_, err := NewRobotConfigLoader(source).Load(filepath.Join(dir, "*.yaml"), "A")
		require.ErrorIs(t, err, readErr)
		require.ErrorContains(t, err, "enumerate")
	})

	t.Run("matching sorting and selected empty are captured", func(t *testing.T) {
		dir := t.TempDir()
		writeRobotYAML(t, dir, "z.yaml", robotYAML("B", "foreign", "finam", 100))
		writeRobotYAML(t, dir, "b.yaml", robotYAML("A", "same", "finam", 100))
		writeRobotYAML(t, dir, "a.yaml", robotYAML("A", "same", "finam", 100))
		writeRobotYAML(t, dir, "ignore.txt", robotYAML("A", "ignored", "finam", 100))

		set, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.NoError(t, err)
		require.Len(t, set.Configs(), 1)
		require.Equal(t, []RobotConfigDiagnostic{
			{Reason: RobotConfigDiagnosticIdenticalDuplicate, Source: filepath.Join(dir, "b.yaml"), AccountID: "A", Name: "same"},
			{Reason: RobotConfigDiagnosticForeignAccount, Source: filepath.Join(dir, "z.yaml"), AccountID: "B", Name: "foreign"},
		}, set.Diagnostics())

		empty, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "missing-*.yaml"), "A")
		require.NoError(t, err)
		require.Zero(t, empty.Len())
		require.Equal(t, []RobotConfigDiagnostic{{
			Reason: RobotConfigDiagnosticEmptySelected, Source: dir, AccountID: "A",
		}}, empty.Diagnostics())
	})

	t.Run("diagnostics getter returns independent copies", func(t *testing.T) {
		dir := t.TempDir()
		writeRobotYAML(t, dir, "foreign.yaml", robotYAML("B", "foreign", "finam", 100))
		set, err := NewOSRobotConfigLoader().Load(filepath.Join(dir, "*.yaml"), "A")
		require.NoError(t, err)
		first := set.Diagnostics()
		first[0].Reason = "caller-mutated"
		require.Equal(t, RobotConfigDiagnosticForeignAccount, set.Diagnostics()[0].Reason)
	})
}

func robotYAML(accountID, name, exchange string, capital int) string {
	exchangeLine := ""
	if exchange != "" {
		exchangeLine = "exchange: \"" + exchange + "\"\n"
	}
	return "account_id: \"" + accountID + "\"\n" +
		"name: \"" + name + "\"\n" +
		"strategy_type: \"FuturesUniversalClassic\"\n" +
		"symbol: \"TEST@TEST\"\n" + exchangeLine +
		"config:\n" +
		"  version: 1\n" +
		"  instrument_type: \"CNY\"\n" +
		"  start_capital: " + fmt.Sprint(capital) + "\n"
}

func writeRobotYAML(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func configFilename(expected map[string]string, name string) string {
	for filename, expectedName := range expected {
		if expectedName == name {
			return filename
		}
	}
	return ""
}

type changedOnRestatSource struct {
	OSRobotConfigSource
	target string
	stats  int
}

func (s *changedOnRestatSource) Stat(name string) (fs.FileInfo, error) {
	info, err := s.OSRobotConfigSource.Stat(name)
	if err != nil || name != s.target {
		return info, err
	}
	s.stats++
	if s.stats == 2 {
		return changedFileInfo{FileInfo: info}, nil
	}
	return info, nil
}

type changedFileInfo struct {
	fs.FileInfo
}

func (i changedFileInfo) ModTime() time.Time {
	return i.FileInfo.ModTime().Add(time.Second)
}
