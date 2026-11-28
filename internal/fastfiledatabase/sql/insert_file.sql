INSERT INTO Files (path_id, file, extension_id, orphaned)
VALUES(
    (SELECT id FROM Paths WHERE path = ?),
    ?,
    (SELECT id FROM Extensions WHERE extension = ?),
    ?
)
ON CONFLICT (path_id, file, extension_id) DO UPDATE SET orphaned = excluded.orphaned;