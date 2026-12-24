package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/payments"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(payments.Name, payments.Run)
}
