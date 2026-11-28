package fastfiledatabase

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
	DB_NAME = "fastfile.db"
	FF_DIR  = ".fastfile"
)

var ignoreDirs = map[string]struct{}{
	FF_DIR: {},
	".git": {},
}

type FileTags struct {
	FileMeta
	Tag string
}

type FileMeta struct {
	Path      string
	File      string
	Extension string
	Orphaned  bool
}

func (fm *FileMeta) parse(path string) {
	fm.Path = filepath.Dir(path)
	fm.File = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	fm.Extension = filepath.Ext(path)
	fm.Orphaned = false
}

func (fm FileMeta) path() string {
	return filepath.Join(fm.Path, fm.File+fm.Extension)
}

func Init() error {
	// create data dir if it doesn't exist
	if _, err := os.Stat(FF_DIR); errors.Is(err, os.ErrNotExist) {
		log.Println("creating", FF_DIR)
		if err := os.Mkdir(FF_DIR, 0755); err != nil {
			return fmt.Errorf("error creating %s: %w", FF_DIR, err)
		}
	}

	// it db already exists, exit with err
	if _, err := os.Stat(filepath.Join(FF_DIR, DB_NAME)); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("error %s already exists", filepath.Join(FF_DIR, DB_NAME))
	}

	// create db
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		return fmt.Errorf("error creating db: %w", err)
	}
	defer db.Close()

	if _, err := db.Exec(createTablesSql); err != nil {
		return fmt.Errorf("error creating tables: %w", err)
	}

	// if err := db.Ping(); err != nil {
	// 	log.Panicln(err)
	// }

	return nil
}

func Sync() error {
	// it db doesn't exists, exit with err
	if _, err := os.Stat(filepath.Join(FF_DIR, DB_NAME)); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("error %s doesn't exist. need to init first", filepath.Join(FF_DIR, DB_NAME))
	}

	// scan files
	var scannedFiles []FileMeta
	if err := filepath.WalkDir(".", getEntries(&scannedFiles)); err != nil {
		return fmt.Errorf("error scanning files: %w", err)
	}

	// open db
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		return fmt.Errorf("error opening db: %w", err)
	}
	defer db.Close()

	//set all orphaned
	if _, err = db.Exec(setallOrphanedSql); err != nil {
		return fmt.Errorf("error setting orphaned: %w", err)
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
		var fMeta FileMeta
		fMeta.parse(path)
		*fm = append(*fm, fMeta)
		return nil
	}
}

func Tag(path, tag string) error {
	// open db
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		return fmt.Errorf("error opening db: %w", err)
	}
	defer db.Close()

	//insert tag
	if _, err = db.Exec(insertTagSql, tag); err != nil {
		return fmt.Errorf("error inserting tag: %w", err)
	}

	//tag file
	var fm FileMeta
	fm.parse(path)
	if _, err = db.Exec(insertFileTagSql, fm.Path, fm.File, fm.Extension, tag); err != nil {
		return fmt.Errorf("error inserting tag: %w", err)
	}

	return nil
}

func ListByFile(path string) ([]FileTags, error) {
	// open db
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		return nil, fmt.Errorf("error opening db: %w", err)
	}
	defer db.Close()

	var fm FileMeta
	fm.parse(path)
	rows, err := db.Query(selectFileSql, fm.Path, fm.File, fm.Extension)
	if err != nil {
		return nil, fmt.Errorf("error querying file: %w", err)
	}
	defer rows.Close()

	var files []FileTags
	for rows.Next() {
		var f FileTags
		if err := rows.Scan(&f.Path, &f.File, &f.Extension, &f.Tag); err != nil {
			return nil, fmt.Errorf("error querying file: %w", err)
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying files: %w", err)
	}

	for _, f := range files {
		fmt.Println(f.Tag)
	}

	return files, nil
}

func ListByTag(tag string) ([]FileTags, error) {
	// open db
	db, err := sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		return nil, fmt.Errorf("error opening db: %w", err)
	}
	defer db.Close()

	rows, err := db.Query(selectTagSql, tag)
	if err != nil {
		return nil, fmt.Errorf("error querying tag: %w", err)
	}
	defer rows.Close()

	var files []FileTags
	for rows.Next() {
		var f FileTags
		if err := rows.Scan(&f.Path, &f.File, &f.Extension, &f.Tag); err != nil {
			return nil, fmt.Errorf("error querying tag: %w", err)
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying tag: %w", err)
	}

	for _, f := range files {
		fmt.Println(f.FileMeta.path())
	}

	return files, nil
}
