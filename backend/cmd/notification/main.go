package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/notification"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(notification.Name, notification.Run)
}
