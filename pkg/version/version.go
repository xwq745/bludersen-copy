package version

import (
	"flag"
	"time"
)

var (
	Version = "dev"

	BuildDate = "Don't have a clue"

	StartDate = time.Now()
)

func init() {
	versionPtr := flag.String("version", Version, "version of the application")
	buildDatePtr := flag.String("build-date", BuildDate, "date and time the application was built")

	flag.Parse()

	Version = *versionPtr
	BuildDate = *buildDatePtr
}
