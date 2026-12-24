package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/billing"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(billing.Name, billing.Run)
}
