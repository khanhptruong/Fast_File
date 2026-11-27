package fastfiledatabase

import (
	"database/sql"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	DB_NAME = "fastfile.db"
	FF_DIR  = ".fastfile"
)

var ignoreDirs = map[string]struct{}{
	FF_DIR: {},
	".git": {},
}

var ErrInitAlreadyExists = errors.New("failed to init, file/dir already exists")

type FileMeta struct {
	Path      string
	File      string
	Extension string
	Orphaned  bool
}

func Init() error {
	// create data dir if it doesn't exist
	if _, err := os.Stat(FF_DIR); errors.Is(err, os.ErrNotExist) {
		log.Println("creating", FF_DIR)
		if err := os.Mkdir(FF_DIR, 0755); err != nil {
			log.Println(err)
			return err
		}
	}

	// it db already exists, exit with err
	if _, err := os.Stat(filepath.Join(FF_DIR, DB_NAME)); !errors.Is(err, os.ErrNotExist) {
		log.Println(filepath.Join(FF_DIR, DB_NAME), "already exists")
		return ErrInitAlreadyExists
	}

	// create db
	log.Println("creating db")
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		log.Panicln(err)
	}
	defer db.Close()

	if _, err := db.Exec(createTablesSql); err != nil {
		log.Println("error creating tables")
		return err
	}

	// if err := db.Ping(); err != nil {
	// 	log.Panicln(err)
	// }

	return nil
}

func Sync() error {
	// scan files
	var scannedFiles []FileMeta
	if err := filepath.WalkDir(".", getEntries(&scannedFiles)); err != nil {
		log.Println("error walking dir")
		return err
	}

	// open db
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		log.Panicln(err)
	}
	defer db.Close()

	//set all orphaned
	if _, err = db.Exec(setallOrphanedSql); err != nil {
		log.Println(err)
	}

	// insert into db
	for _, file := range scannedFiles {
		if _, err = db.Exec(insertPathSql, file.Path); err != nil {
			log.Println(err)
		}
		if _, err = db.Exec(insertExtensionSql, file.Extension); err != nil {
			log.Println(err)
		}
		if _, err = db.Exec(insertFileSql, file.Path, file.File, file.Extension, file.Orphaned); err != nil {
			log.Println(err)
		}
	}

	return nil
}

func getEntries(fm *[]FileMeta) fs.WalkDirFunc {
	return func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if _, ok := ignoreDirs[d.Name()]; ok {
				return fs.SkipDir
			}
			return nil
		}
		fMeta := FileMeta{
			Path:      filepath.Dir(path),
			File:      strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
			Extension: filepath.Ext(path),
			Orphaned:  false,
		}
		*fm = append(*fm, fMeta)
		return nil
	}
}
