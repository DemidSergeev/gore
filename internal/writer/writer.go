package writer

import (
	"log"
	"os"
	"path/filepath"
)

func OutputDSL(path string, dslContent string) {
	outputDir := filepath.Dir(path)
	os.MkdirAll(outputDir, 0755)

	if err := os.WriteFile(path, []byte(dslContent), 0644); err != nil {
		log.Fatalf("Write failed: %v", err)
	}
	log.Printf("DSL saved to: %q\n", path)
}
