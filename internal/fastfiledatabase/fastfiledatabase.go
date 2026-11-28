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

func (fm FileMeta) cat() string {
	return filepath.Join(fm.Path, fm.File+fm.Extension)
}

type FastFileDb struct {
	db *sql.DB
}

func (ffdb *FastFileDb) Open() error {
	// it db doesn't exists, exit with err
	if _, err := os.Stat(filepath.Join(FF_DIR, DB_NAME)); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("error %s doesn't exist. need to init first", filepath.Join(FF_DIR, DB_NAME))
	}

	// open db
	var err error
	ffdb.db, err = sql.Open("sqlite", filepath.Join(FF_DIR, DB_NAME))
	if err != nil {
		return fmt.Errorf("error opening db: %w", err)
	}

	return nil
}

func (ffdb FastFileDb) Close() error {
	err := ffdb.db.Close()
	return err
}

func (ffdb FastFileDb) Init() error {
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

func (ffdb FastFileDb) Sync() error {
	// scan files
	var scannedFiles []FileMeta
	if err := filepath.WalkDir(".", getEntries(&scannedFiles)); err != nil {
		return fmt.Errorf("error scanning files: %w", err)
	}

	//set all orphaned
	if _, err := ffdb.db.Exec(setallOrphanedSql); err != nil {
		return fmt.Errorf("error setting orphaned: %w", err)
	}

	// insert into db
	for _, file := range scannedFiles {
		if _, err := ffdb.db.Exec(insertPathSql, file.Path); err != nil {
			log.Println(err)
		}
		if _, err := ffdb.db.Exec(insertExtensionSql, file.Extension); err != nil {
			log.Println(err)
		}
		if _, err := ffdb.db.Exec(insertFileSql, file.Path, file.File, file.Extension, file.Orphaned); err != nil {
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

func (ffdb FastFileDb) Tag(path, tag string) error {
	//insert tag
	if _, err := ffdb.db.Exec(insertTagSql, tag); err != nil {
		return fmt.Errorf("error inserting tag: %w", err)
	}

	//tag file
	var fm FileMeta
	fm.parse(path)
	if _, err := ffdb.db.Exec(insertFileTagSql, fm.Path, fm.File, fm.Extension, tag); err != nil {
		return fmt.Errorf("error inserting tag: %w", err)
	}

	return nil
}

func (ffdb FastFileDb) ListFiles(tag string) ([]string, error) {
	rows, err := ffdb.db.Query(selectFileSql, tag)
	if err != nil {
		return nil, fmt.Errorf("error querying tag: %w", err)
	}
	defer rows.Close()

	var files []string
	for rows.Next() {
		var f FileMeta
		if err := rows.Scan(&f.Path, &f.File, &f.Extension); err != nil {
			return nil, fmt.Errorf("error querying tag: %w", err)
		}
		files = append(files, f.cat())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying tag: %w", err)
	}

	for _, f := range files {
		fmt.Println(f)
	}

	return files, nil
}

func (ffdb FastFileDb) ListTags(path string) ([]string, error) {
	var fm FileMeta
	fm.parse(path)
	rows, err := ffdb.db.Query(selectTagSql, fm.Path, fm.File, fm.Extension)
	if err != nil {
		return nil, fmt.Errorf("error querying file: %w", err)
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("error querying file: %w", err)
		}
		tags = append(tags, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying files: %w", err)
	}

	for _, t := range tags {
		fmt.Println(t)
	}

	return tags, nil
}

func (ffdb FastFileDb) ListAllFiles() ([]FileMeta, error) {
	rows, err := ffdb.db.Query(selectAllFilesSql)
	if err != nil {
		return nil, fmt.Errorf("error querying file: %w", err)
	}
	defer rows.Close()

	var files []FileMeta
	for rows.Next() {
		var f FileMeta
		if err := rows.Scan(&f.Path, &f.File, &f.Extension); err != nil {
			return nil, fmt.Errorf("error querying file: %w", err)
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying files: %w", err)
	}

	for _, f := range files {
		fmt.Println(f.cat())
	}

	return files, nil
}

func (ffdb FastFileDb) ListAllTags() ([]string, error) {
	rows, err := ffdb.db.Query(selectAllTagsSql)
	if err != nil {
		return nil, fmt.Errorf("error querying file: %w", err)
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("error querying file: %w", err)
		}
		tags = append(tags, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying files: %w", err)
	}

	for _, t := range tags {
		fmt.Println(t)
	}

	return tags, nil
}

func (ffdb FastFileDb) ListOrphaned() ([]FileMeta, error) {
	rows, err := ffdb.db.Query(selectOrphanedSql)
	if err != nil {
		return nil, fmt.Errorf("error querying file: %w", err)
	}
	defer rows.Close()

	var files []FileMeta
	for rows.Next() {
		var f FileMeta
		if err := rows.Scan(&f.Path, &f.File, &f.Extension); err != nil {
			return nil, fmt.Errorf("error querying file: %w", err)
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errory querying files: %w", err)
	}

	for _, f := range files {
		fmt.Println(f.cat())
	}

	return files, nil
}

func (ffdb FastFileDb) DeleteOrphaned() error {
	//delete
	if _, err := ffdb.db.Exec(deleteOrphanedSql); err != nil {
		return fmt.Errorf("error deleting orphaned tag: %w", err)
	}

	return nil
}
