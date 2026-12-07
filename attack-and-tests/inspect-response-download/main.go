package main

import (
	"os"

	"oktopus/attack-and-tests/aclrun"
)

func main() {
	os.Exit(aclrun.RunInspectSuite(aclrun.InspectResponseDownload(), os.Args[1:]))
}