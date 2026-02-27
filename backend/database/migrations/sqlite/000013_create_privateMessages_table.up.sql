  CREATE TABLE IF NOT EXISTS privateMessages (
	id INTEGER PRIMARY KEY,
	senderid INTEGER,
	recieverId INTEGER,
	message TEXT
  );