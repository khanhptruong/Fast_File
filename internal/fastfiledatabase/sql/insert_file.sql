INSERT OR IGNORE INTO Files (path_id, file, extension_id, orphaned)
VALUES(
(SELECT id FROM Paths WHERE path = ?),
?,
(SELECT id FROM Extensions WHERE extension = ?),
?
);