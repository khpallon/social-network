  CREATE TABLE IF NOT EXISTS groupMessages (
	id INTEGER PRIMARY KEY,
	senderId INTEGER,
	groupId INTEGER,
	message TEXT
  )