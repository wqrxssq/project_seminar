package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/content"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(content.Name, content.Run)
}
