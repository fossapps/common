// Command scaffold generates database migrations for ApexSudo backend services.
package main

import (
	"os"

	"github.com/fossapps/common/cmd/scaffold/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
