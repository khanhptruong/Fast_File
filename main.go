package main

import (
	ffdb "fastfile/internal/fastfiledatabase"
	"flag"
	"fmt"
	"log"
	"os"
)

const (
	CMD_STR_INIT = "init"
	CMD_STR_SYNC = "sync"
	CMD_STR_TAG  = "tag"
	CMD_STR_LIST = "ls"
)

func main() {
	cmds := struct {
		init *flag.FlagSet
		sync *flag.FlagSet
		tag  *flag.FlagSet
		list *flag.FlagSet
	}{}
	cmds.init = flag.NewFlagSet(CMD_STR_INIT, flag.ExitOnError)
	cmds.sync = flag.NewFlagSet(CMD_STR_SYNC, flag.ExitOnError)
	cmds.tag = flag.NewFlagSet(CMD_STR_TAG, flag.ExitOnError)
	tagFlags := struct {
		file string
		tag  string
	}{}
	cmds.tag.StringVar(&tagFlags.file, "f", "NULL", "target file")
	cmds.tag.StringVar(&tagFlags.tag, "t", "NULL", "tag to attach to file")
	cmds.list = flag.NewFlagSet(CMD_STR_LIST, flag.ExitOnError)

	if len(os.Args) < 2 {
		log.Println("expected a subcommand")
		return
	}

	switch os.Args[1] {
	case CMD_STR_INIT:
		fmt.Printf("initializing...")
		if err := ffdb.Init(); err != nil {
			log.Println("error initializing:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_SYNC:
		fmt.Printf("syncing...")
		if err := ffdb.Sync(); err != nil {
			log.Println("error syncing:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_TAG:
		cmds.tag.Parse(os.Args[2:])
		if tagFlags.file == "NULL" {
			log.Println("error miising file parameter")
			break
		}
		if tagFlags.tag == "NULL" {
			log.Println("error miising tag parameter")
			break
		}
		fmt.Printf("tagging %s with %s...", tagFlags.file, tagFlags.tag)
		if err := ffdb.Tag(tagFlags.file, tagFlags.tag); err != nil {
			log.Println("error tagging:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_LIST:
		fmt.Println("TODO")
	default:
		log.Println("invalid subcommand")
	}
}
