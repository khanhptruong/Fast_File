SELECT Paths.path, Files.file, Extensions.extension
FROM Files
JOIN Paths ON Files.path_id = Paths.id, Extensions ON Files.extension_id = Extensions.id;