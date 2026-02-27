CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY,
	nickname TEXT,
	email TEXT,
	passwordHash BLOB,
	firstName TEXT,
	lastName TEXT,
	dateOfBirth INTEGER,
	image TEXT,
	about TEXT,
	public INTEGER,
	createdAt TEXT
  );