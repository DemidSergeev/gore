package writer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/DemidSergeev/gore/internal/logger"
)

func OutputDSL(path string, dslContent string) error {
	logger.Log.Info("writing DSL to file")
	outputDir := filepath.Dir(path)
	os.MkdirAll(outputDir, 0755)

	if err := os.WriteFile(path, []byte(dslContent), 0644); err != nil {
		return fmt.Errorf("failed to write to %q: %w", path, err)
	}
	logger.Log.Info("DSL written to file", "path", path)
	return nil
}
