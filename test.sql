BEGIN TRANSACTION;

INSERT OR IGNORE INTO Tags (tag)
VALUES ('testtag');

INSERT OR IGNORE INTO File_Tags (file_id, tag_id)
VALUES (
    (SELECT id FROM Files WHERE 
        path_id = (SELECT id FROM Paths WHERE path = '.') AND
        file = 'todo' AND
        extension_id = (SELECT id FROM Extensions WHERE extension = '.org')
    ),
    (SELECT id FROM Tags WHERE tag = 'testtag')
);

COMMIT;