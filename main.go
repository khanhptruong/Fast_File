package main

import (
	"fastfile/internal/ffdb"
)

func main() {
	ffdb.Init()
	ffdb.Sync()
}
