  CREATE TABLE IF NOT EXISTS posts (
	id INTEGER PRIMARY KEY,
	title TEXT,
	body TEXT,
	userId INTEGER,
	groupId INTEGER,
	visibility INTEGER,
	createdAt INTEGER
  );