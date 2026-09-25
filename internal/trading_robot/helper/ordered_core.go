package helper

import (
	"bytes"

	"go.uber.org/zap/zapcore"
)

// orderedCore — zapcore.Core с фиксированным порядком полей лог-записи:
//
//	ts, level, robot_id, run_id, request_id, <остальные поля>, caller, message
//
// Стандартный zapcore.jsonEncoder порядок захардкожен (level → ts → caller → message →
// with-поля → поля), и context-поля из logger.With(...) сериализуются в момент With —
// переупорядочить их на этапе EncodeEntry нельзя. Поэтому orderedCore перехватывает
// With (накапливает поля у себя) и на Write собирает запись из четырёх энкодеров
// (у каждого включён только свой блок — zap пропускает блоки с пустым ключом):
//
//	tsEnc    — только ts;
//	levelEnc — только level;
//	flds     — только поля (robot_id/run_id/request_id первыми, затем остальные);
//	tail     — только caller + message (+ stacktrace после message).
type orderedCore struct {
	lvl      zapcore.LevelEnabler
	ws       zapcore.WriteSyncer
	tsEnc    zapcore.Encoder
	levelEnc zapcore.Encoder
	flds     zapcore.Encoder
	tail     zapcore.Encoder
	ctx      []zapcore.Field // поля из With(); copy-on-write
}

// priorityLogKeys — ключи, которые всегда идут первыми в блоке полей (в этом порядке).
var priorityLogKeys = []string{"robot_id", "robot_name", "run_id", "request_id"}

func isPriorityKey(key string) bool {
	for _, k := range priorityLogKeys {
		if k == key {
			return true
		}
	}
	return false
}

var _ zapcore.Core = (*orderedCore)(nil)

// newOrderedEncoderConfig — базовый EncoderConfig; блоки включаются установкой соответствующего ключа.
func newOrderedEncoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
}

// NewOrderedCore создаёт zapcore.Core с фиксированным порядком полей лог-записи
// (см. orderedCore). ws может быть MultiWriteSyncer — запись пишется в него один раз.
func NewOrderedCore(ws zapcore.WriteSyncer, lvl zapcore.LevelEnabler) zapcore.Core {
	tsCfg := newOrderedEncoderConfig()
	tsCfg.TimeKey = "ts"

	levelCfg := newOrderedEncoderConfig()
	levelCfg.LevelKey = "level"

	// flds: все ключи пустые — EncodeEntry кодирует только переданные поля.
	fldsCfg := newOrderedEncoderConfig()

	tailCfg := newOrderedEncoderConfig()
	tailCfg.CallerKey = "caller"
	tailCfg.MessageKey = "message"
	tailCfg.StacktraceKey = "stacktrace"

	return &orderedCore{
		lvl:      lvl,
		ws:       ws,
		tsEnc:    zapcore.NewJSONEncoder(tsCfg),
		levelEnc: zapcore.NewJSONEncoder(levelCfg),
		flds:     zapcore.NewJSONEncoder(fldsCfg),
		tail:     zapcore.NewJSONEncoder(tailCfg),
	}
}

func (c *orderedCore) Enabled(lvl zapcore.Level) bool { return c.lvl.Enabled(lvl) }

func (c *orderedCore) Level() zapcore.Level { return zapcore.LevelOf(c.lvl) }

// With накапливает context-поля, не отдавая их энкодеру (переупорядочивание на Write).
func (c *orderedCore) With(fields []zapcore.Field) zapcore.Core {
	clone := *c
	clone.ctx = append(c.ctx[:len(c.ctx):len(c.ctx)], fields...) // full-slice expr — без алиасинга
	return &clone
}

func (c *orderedCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *orderedCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	all := make([]zapcore.Field, 0, len(c.ctx)+len(fields))
	all = append(all, c.ctx...)
	all = append(all, fields...)

	// Priority-ключи первыми — строго в порядке priorityLogKeys (первое вхождение, без дублей),
	// затем остальные поля — в порядке появления.
	rest := make([]zapcore.Field, 0, len(all))
	for _, f := range all {
		if !isPriorityKey(f.Key) {
			rest = append(rest, f)
		}
	}
	prio := make([]zapcore.Field, 0, len(priorityLogKeys))
	for _, key := range priorityLogKeys {
		for _, f := range all {
			if f.Key == key {
				prio = append(prio, f)
				break
			}
		}
	}
	ordered := append(prio, rest...) //nolint:gocritic // append на свежий слайс — безопасно

	// EncodeEntry возвращает буфер с '}' + '\n' в конце — '\n' обрезаем, '}' снимаем срезами.
	tsBuf, err := c.tsEnc.EncodeEntry(ent, nil)
	if err != nil {
		return err
	}
	levelBuf, err := c.levelEnc.EncodeEntry(ent, nil)
	if err != nil {
		return err
	}
	fldsBuf, err := c.flds.EncodeEntry(ent, ordered)
	if err != nil {
		return err
	}
	tailBuf, err := c.tail.EncodeEntry(ent, nil)
	if err != nil {
		return err
	}

	// Склейка: {"ts":..,"level":".." + [,"ключ":значение,..] + ,"caller":..,"message":..}
	tsBuf.TrimNewline()
	levelBuf.TrimNewline()
	fldsBuf.TrimNewline()
	tailBuf.TrimNewline()

	out := &bytes.Buffer{}
	out.WriteByte('{')
	ts := tsBuf.Bytes()
	out.Write(ts[1 : len(ts)-1]) // без '{}'
	out.WriteByte(',')
	lv := levelBuf.Bytes()
	out.Write(lv[1 : len(lv)-1]) // без '{}'
	if fb := fldsBuf.Bytes(); len(fb) > 2 {
		out.WriteByte(',')
		out.Write(fb[1 : len(fb)-1]) // без '{}'
	}
	out.WriteByte(',')
	out.Write(tailBuf.Bytes()[1:]) // без открывающей '{'
	out.WriteByte('\n')

	if _, err := c.ws.Write(out.Bytes()); err != nil {
		return err
	}
	if ent.Level > zapcore.ErrorLevel {
		// Синхронизация при error+ — как в zapcore.ioCore.
		return c.ws.Sync()
	}
	return nil
}

func (c *orderedCore) Sync() error { return c.ws.Sync() }
