package fastfiledatabase

import (
	_ "embed"
)

//go:embed sql/create_tables.sql
var createTablesSql string

//go:embed sql/delete_orphaned.sql
var deleteOrphanedSql string

//go:embed sql/insert_extension.sql
var insertExtensionSql string

//go:embed sql/insert_file.sql
var insertFileSql string

//go:embed sql/insert_path.sql
var insertPathSql string

//go:embed sql/insert_file_tag.sql
var insertFileTagSql string

//go:embed sql/insert_tag.sql
var insertTagSql string

//go:embed sql/select_tag.sql
var selectTagSql string

//go:embed sql/select_file.sql
var selectFileSql string

//go:embed sql/select_orphaned.sql
var selectOrphanedSql string

//go:embed sql/selectall_files.sql
var selectAllFilesSql string

//go:embed sql/selectall_tags.sql
var selectAllTagsSql string

//go:embed sql/setall_orphaned.sql
var setallOrphanedSql string
