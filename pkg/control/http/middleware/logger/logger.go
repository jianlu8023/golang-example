package logger

import (
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Logger 创建 gin 访问日志中间件。
//
// gin.LoggerWithConfig 在 Output 非 nil 时只写 Output、不再写 gin.DefaultWriter，
// 因此这里把 Output 设为 zapLoggerAdapter：控制台一路原样写 gin.DefaultWriter（保留彩色），
// 文件一路按行写入 zap logger（复用现有 logger 配置的文件管道，如 logs/app.log）。
//
// @param logger *zap.SugaredLogger 访问日志写入的 zap logger（可为 nil，nil 时仅控制台输出）。
// @return gin.HandlerFunc
func Logger(logger *zap.SugaredLogger) gin.HandlerFunc {
	var output io.Writer
	if logger != nil {
		output = newZapLoggerAdapter(logger)
	}

	return gin.LoggerWithConfig(gin.LoggerConfig{
		Output: output,
		Formatter: func(params gin.LogFormatterParams) string {
			var statusColor, methodColor, resetColor string
			if params.IsOutputColor() {
				statusColor = params.StatusCodeColor()
				methodColor = params.MethodColor()
				resetColor = params.ResetColor()
			}
			if params.Latency > time.Minute {
				// Truncate in a golang < 1.8 safe way
				params.Latency = params.Latency - params.Latency%time.Second
			}
			decodedPath, err := url.QueryUnescape(maskSensitiveQuery(params.Path))
			if err != nil {
				// If decoding fails, fall back to the original path
				decodedPath = params.Path
			}
			//formatter := fmt.Sprintf("%v %s %3d %s %13v | %15s |%s %-7s %s %#v\n%s",
			//	params.TimeStamp.Format("2006-01-02 15:04:05.000"),
			//	statusColor, params.StatusCode, resetColor,
			//	params.Latency,
			//	params.ClientIP,
			//	methodColor, params.Method, resetColor,
			//	decodedPath,
			//	params.ErrorMessage,
			//)

			formatter := fmt.Sprintf("%s %3d %s %13v | %15s |%s %-7s %s %#v\n%s",
				statusColor, params.StatusCode, resetColor,
				params.Latency,
				params.ClientIP,
				methodColor, params.Method, resetColor,
				decodedPath,
				params.ErrorMessage,
			)
			return formatter
		},
	})
}

// sensitiveQueryPrefixes 命中这些路径前缀的请求，query string 可能携带授权码、token 等敏感信息，
// 访问日志（控制台 + 文件）中将 query 整体替换为 ?***（参考 new-api 对 /api/oauth/、/oauth/ 的处理）。
var sensitiveQueryPrefixes = []string{"/api/oauth/", "/oauth/"}

// maskSensitiveQuery 对敏感前缀路径截断 query string，非敏感路径原样返回。
func maskSensitiveQuery(rawPath string) string {
	for _, prefix := range sensitiveQueryPrefixes {
		if strings.HasPrefix(rawPath, prefix) {
			if path, _, found := strings.Cut(rawPath, "?"); found {
				return path + "?***"
			}
			return rawPath
		}
	}
	return rawPath
}
