package fastfiledatabase

import (
	_ "embed"
)

//go:embed sql/create_tables.sql
var createTablesSql string

//go:embed sql/insert_path.sql
var insertPathSql string

//go:embed sql/insert_extension.sql
var insertExtensionSql string

//go:embed sql/insert_file.sql
var insertFileSql string
