package main

import (
	ffdb "fastfile/internal/fastfiledatabase"
	"flag"
	"fmt"
	"log"
	"os"
)

const (
	CMD_STR_INIT    = "init"
	CMD_STR_SYNC    = "sync"
	CMD_STR_PURGE   = "purge"
	CMD_STR_TAG     = "tag"
	CMD_STR_LIST    = "ls"
	CMD_STR_LISTALL = "la"
)

func main() {
	cmds := struct {
		init    *flag.FlagSet
		sync    *flag.FlagSet
		purge   *flag.FlagSet
		tag     *flag.FlagSet
		list    *flag.FlagSet
		listall *flag.FlagSet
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
		listall struct {
			file     bool
			tag      bool
			orphaned bool
		}
	}{}
	cmds.init = flag.NewFlagSet(CMD_STR_INIT, flag.ExitOnError)
	cmds.sync = flag.NewFlagSet(CMD_STR_SYNC, flag.ExitOnError)
	cmds.purge = flag.NewFlagSet(CMD_STR_PURGE, flag.ExitOnError)
	cmds.tag = flag.NewFlagSet(CMD_STR_TAG, flag.ExitOnError)
	cmds.tag.StringVar(&flags.tag.file, "f", "NULL", "target file")
	cmds.tag.StringVar(&flags.tag.tag, "t", "NULL", "tag to attach to file")
	cmds.list = flag.NewFlagSet(CMD_STR_LIST, flag.ExitOnError)
	cmds.list.StringVar(&flags.list.file, "f", "NULL", "list tags of file")
	cmds.list.StringVar(&flags.list.tag, "t", "NULL", "list files with tag")
	cmds.listall = flag.NewFlagSet(CMD_STR_LISTALL, flag.ExitOnError)
	cmds.listall.BoolVar(&flags.listall.file, "f", false, "list all files")
	cmds.listall.BoolVar(&flags.listall.tag, "t", false, "list all tags")
	cmds.listall.BoolVar(&flags.listall.orphaned, "o", false, "list all orphans")

	if len(os.Args) < 2 {
		log.Println("expected a subcommand")
		return
	}

	var myDb ffdb.FastFileDb

	if os.Args[1] == CMD_STR_INIT {
		fmt.Printf("initializing...")
		if err := myDb.Init(); err != nil {
			log.Println("error initializing:", err)
		}
		fmt.Println("DONE")
		return
	}

	if err := myDb.Open(); err != nil {
		log.Println("error opening db", err)
		return
	}
	defer myDb.Close()

	switch os.Args[1] {
	case CMD_STR_SYNC:
		fmt.Printf("syncing...")
		if err := myDb.Sync(); err != nil {
			log.Println("error syncing:", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_PURGE:
		fmt.Printf("purging...")
		if err := myDb.DeleteOrphaned(); err != nil {
			log.Println("error purging", err)
			break
		}
		fmt.Println("DONE")
	case CMD_STR_TAG:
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
		cmds.list.Parse(os.Args[2:])
		if flags.list.file != "NULL" {
			if _, err := myDb.ListTags(flags.list.file); err != nil {
				log.Println("error listing", err)
				break
			}
		} else if flags.list.tag != "NULL" {
			if _, err := myDb.ListFiles(flags.list.tag); err != nil {
				log.Println("error listing", err)
				break
			}
		} else {
			log.Println("error miising parameter, expected file or tag")
		}
	case CMD_STR_LISTALL:
		cmds.listall.Parse(os.Args[2:])
		if flags.listall.file != false {
			if _, err := myDb.ListAllFiles(); err != nil {
				log.Println("error listing", err)
				break
			}
		} else if flags.listall.tag != false {
			if _, err := myDb.ListAllTags(); err != nil {
				log.Println("error listing", err)
				break
			}
		} else if flags.listall.orphaned != false {
			if _, err := myDb.ListOrphaned(); err != nil {
				log.Println("error listing", err)
				break
			}
		} else {
			log.Println("error missing parameter")
		}
	default:
		log.Println("invalid subcommand")
	}
}
