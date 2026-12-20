package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/membership"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(membership.Name, membership.Run)
}
