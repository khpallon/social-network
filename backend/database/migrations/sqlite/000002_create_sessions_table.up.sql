  CREATE TABLE IF NOT EXISTS sessions (
	id INTEGER PRIMARY KEY,
	userId INTEGER,
	sessionHash BLOB,
	createdAt INTEGER
  );