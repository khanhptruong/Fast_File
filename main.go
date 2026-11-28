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
	flags := struct {
		tag struct {
			file string
			tag  string
		}
		list struct {
			file string
			tag  string
		}
	}{}
	cmds.init = flag.NewFlagSet(CMD_STR_INIT, flag.ExitOnError)
	cmds.sync = flag.NewFlagSet(CMD_STR_SYNC, flag.ExitOnError)
	cmds.tag = flag.NewFlagSet(CMD_STR_TAG, flag.ExitOnError)
	cmds.tag.StringVar(&flags.tag.file, "f", "NULL", "target file")
	cmds.tag.StringVar(&flags.tag.tag, "t", "NULL", "tag to attach to file")
	cmds.list = flag.NewFlagSet(CMD_STR_LIST, flag.ExitOnError)
	cmds.list.StringVar(&flags.list.file, "f", "NULL", "list tags of file")
	cmds.list.StringVar(&flags.list.tag, "t", "NULL", "list files with tag")

	if len(os.Args) < 2 {
		log.Println("expected a subcommand")
		return
	}

	var myDb ffdb.FastFileDb

	switch os.Args[1] {
	case CMD_STR_INIT:
		fmt.Printf("initializing...")
		if err := myDb.Init(); err != nil {
			log.Println("error initializing:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_SYNC:
		if err := myDb.Open(); err != nil {
			log.Println("error opening db", err)
		}
		defer myDb.Close()
		fmt.Printf("syncing...")
		if err := myDb.Sync(); err != nil {
			log.Println("error syncing:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_TAG:
		if err := myDb.Open(); err != nil {
			log.Println("error opening db", err)
		}
		defer myDb.Close()
		cmds.tag.Parse(os.Args[2:])
		if flags.tag.file == "NULL" {
			log.Println("error miising file parameter")
			break
		}
		if flags.tag.tag == "NULL" {
			log.Println("error miising tag parameter")
			break
		}
		fmt.Printf("tagging %s with %s...", flags.tag.file, flags.tag.tag)
		if err := myDb.Tag(flags.tag.file, flags.tag.tag); err != nil {
			log.Println("error tagging:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_LIST:
		if err := myDb.Open(); err != nil {
			log.Println("error opening db", err)
		}
		defer myDb.Close()
		cmds.list.Parse(os.Args[2:])
		if flags.list.file != "NULL" {
			if _, err := myDb.ListByFile(flags.list.file); err != nil {
				log.Println("error listing", err)
				return
			}
		} else if flags.list.tag != "NULL" {
			if _, err := myDb.ListByTag(flags.list.tag); err != nil {
				log.Println("error listing", err)
				return
			}
		} else {
			log.Println("error miising parameter, expected file or tag")
		}
	default:
		log.Println("invalid subcommand")
	}
}
