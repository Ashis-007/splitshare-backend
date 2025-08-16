package main

import (
	"github.com/Ashis-007/splitshare/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, err := logger.InitializeLogger("development", "info", "splitshare", "1.0.0")
	if err != nil {
		panic("failed to initialize logger")
	}
	defer logger.Sync() // Flush buffered logs

	// Start server
	logger.Info("Starting server", zap.String("port", ":8080"))
	logger.Error("New error", zap.Error(err))
}
