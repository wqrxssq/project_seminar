package main

import "github.com/wqrxssq/project_seminar/backend/internal/platform/process"

func main() {
	process.Main("passport", process.PingOnly("passport"))
}
