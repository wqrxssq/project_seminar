package main

import (
	"github.com/wqrxssq/project_seminar/backend/internal/identity"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/process"
)

func main() {
	process.Main(identity.Name, identity.Run)
}
