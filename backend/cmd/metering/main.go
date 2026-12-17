package main

import "github.com/wqrxssq/project_seminar/backend/internal/platform/process"

func main() {
	process.Main("metering", process.PingOnly("metering"))
}
