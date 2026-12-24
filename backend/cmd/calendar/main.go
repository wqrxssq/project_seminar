package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/calendar"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(calendar.Name, calendar.Run)
}
