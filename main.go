package main

import (
	ffdb "fastfile/internal/fastfiledatabase"
)

func main() {
	ffdb.Init()
	ffdb.Sync()
}
