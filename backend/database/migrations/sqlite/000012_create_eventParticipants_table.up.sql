  CREATE TABLE IF NOT EXISTS eventParticipants (
	id INTEGER PRIMARY KEY,
	eventId INTEGER,
	userId INTEGER,
	going INTEGER
  );