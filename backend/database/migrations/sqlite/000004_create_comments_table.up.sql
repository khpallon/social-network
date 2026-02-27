  CREATE TABLE IF NOT EXISTS comments (
	id INTEGER PRIMARY KEY,
	body TEXT,
	userId INTEGER,
	postId INTEGER,
	createdAt INTEGER
  );