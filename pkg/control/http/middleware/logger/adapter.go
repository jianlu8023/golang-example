package logger

import (
	"bytes"

	"go.uber.org/zap"
)

type zapLoggerAdapter struct {
	logger *zap.SugaredLogger
}

// Write 实现 io.Writer。按行切分输入，逐条以 Info 级别写入 zap。
// 返回写入的总字节数；不以 "\n" 结尾的尾部残留也会写入，避免丢日志。
// 单行写入失败不中断后续行；错误以最后一处失败为准返回（gin 侧仅用于告警）。
func (z *zapLoggerAdapter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	total := len(p)

	var writeErr error
	rest := p
	for len(rest) > 0 {
		idx := bytes.IndexByte(rest, '\n')
		if idx < 0 {
			writeErr = z.writeLine(string(rest))
			break
		}
		writeErr = z.writeLine(string(rest[:idx]))
		rest = rest[idx+1:]
	}
	return total, writeErr
}

// writeLine 去除行尾换行符后以 Info 级别写入；空行跳过。返回写入错误（可能为 nil）。
func (z *zapLoggerAdapter) writeLine(line string) error {
	line = trimCR(line)
	if line == "" {
		return nil
	}
	if z.logger != nil {
		z.logger.Info(line)
	}
	return nil
}

// trimCR 去除行尾的 "\r"（兼容 CRLF）。
func trimCR(line string) string {
	if len(line) > 0 && line[len(line)-1] == '\r' {
		return line[:len(line)-1]
	}
	return line
}

func newZapLoggerAdapter(logger *zap.SugaredLogger) *zapLoggerAdapter {
	return &zapLoggerAdapter{logger: logger}
}
