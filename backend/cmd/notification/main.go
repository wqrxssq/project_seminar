package main

import "github.com/wqrxssq/project_seminar/backend/internal/platform/process"

func main() {
	process.Main("notification", process.PingOnly("notification"))
}
