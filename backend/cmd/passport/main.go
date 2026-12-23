package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/passport"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(passport.Name, passport.Run)
}
