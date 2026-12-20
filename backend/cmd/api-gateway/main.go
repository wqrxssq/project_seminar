package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/gateway"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(gateway.Name, gateway.Run)
}
