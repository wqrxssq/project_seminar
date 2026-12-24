package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/documents"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(documents.Name, documents.Run)
}
