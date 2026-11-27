package ffdb

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const (
	DB_NAME           = "fastfile.db"
	FF_DIR            = ".fastfile"
	CREATE_TABLES_SQL = `
CREATE TABLE IF NOT EXISTS Paths (
    id INTEGER PRIMARY KEY,
    path TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS Extensions (
    id INTEGER PRIMARY KEY,
    extension TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS Files (
    id INTEGER PRIMARY KEY,
    path_id TEXT NOT NULL,
    file TEXT NOT NULL,
    extension_id TEXT NOT NULL,
    orphaned INTEGER NOT NULL,
    FOREIGN KEY (path_id) REFERENCES Paths(id) ON UPDATE CASCADE,
    FOREIGN KEY (extension_id) REFERENCES Extensions(id) ON UPDATE CASCADE
);

CREATE TABLE IF NOT EXISTS Tags (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS File_Tags (
    file_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (file_id, tag_id),
    FOREIGN KEY (file_id) REFERENCES Files(id) ON UPDATE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES Tags(id) ON UPDATE CASCADE
);`
)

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

	if _, err := db.Exec(CREATE_TABLES_SQL); err != nil {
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
	var fm []FileMeta
	if err := filepath.WalkDir(".", getEntries(&fm)); err != nil {
		log.Println("error walking dir")
		return err
	}

	// insert indo db
	// TODO

	return nil
}

func getEntries(fm *[]FileMeta) fs.WalkDirFunc {
	return func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Dir(path) == FF_DIR {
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

func printEntries(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if d.IsDir() {
		return nil
	}
	if filepath.Dir(path) == FF_DIR {
		return nil
	}
	fmt.Println("+", filepath.Dir(path), "+", strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), "+", filepath.Ext(path))
	return nil
}
