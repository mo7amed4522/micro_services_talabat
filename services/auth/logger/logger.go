package logger

import (
	commonlogger "talabat/common/logger"

	"go.uber.org/zap"
)

func New(level, path string) (*zap.Logger, error) {
	return commonlogger.New(commonlogger.Config{Level: level, Path: path})
}
