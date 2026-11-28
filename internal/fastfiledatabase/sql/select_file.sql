SELECT 
    Paths.path, 
    Files.file, 
    Extensions.extension
FROM File_Tags
JOIN
    Files ON File_Tags.file_id = Files.id,
    Tags ON File_Tags.tag_id = Tags.id,
    Paths ON Files.path_id = Paths.id, 
    Extensions ON Files.extension_id = Extensions.id
WHERE
    Tags.tag = ? AND Files.orphaned = FALSE;