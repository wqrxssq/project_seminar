package main

import "github.com/wqrxssq/project_seminar/backend/internal/platform/process"

func main() {
	process.Main("api-gateway", process.PingOnly("api-gateway"))
}
