  CREATE TABLE IF NOT EXISTS events (
	id INTEGER PRIMARY KEY,
	groupId INTEGER,
	creatorId INTEGER,
	title TEXT,
	description TEXT,
	eventTime INTEGER
  );