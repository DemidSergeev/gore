package main

import (
	"time"

	"github.com/DemidSergeev/gore/internal/cli"
	"github.com/DemidSergeev/gore/internal/logger"
)

func main() {
	start := time.Now()
	cli.Execute()

	duration := time.Since(start)
	logger.Log.Info("Analysis completed", "duration", duration)
}
