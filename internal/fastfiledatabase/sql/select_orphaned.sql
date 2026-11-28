SELECT 
    Paths.path, 
    Files.file, 
    Extensions.extension
FROM Files
JOIN
    Paths ON path_id = Paths.id, 
    Extensions ON extension_id = Extensions.id
WHERE
    orphaned = TRUE;