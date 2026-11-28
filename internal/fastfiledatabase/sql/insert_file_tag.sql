INSERT OR IGNORE INTO File_Tags (file_id, tag_id)
VALUES (
    (SELECT id FROM Files WHERE 
        path_id = (SELECT id FROM Paths WHERE path = ?) AND
        file = ? AND
        extension_id = (SELECT id FROM Extensions WHERE extension = ?)
    ),
    (SELECT id FROM Tags WHERE tag = ?)
);
