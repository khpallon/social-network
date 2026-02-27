package database

func UpdateUserPublicState(userid int, isPublic bool) {
	_, err := database.Exec("UPDATE users SET public = ? WHERE id = ?", isPublic, userid)

	if err != nil {
		panic(err)
	}
}

func UpdateSession(session string, expire int64, userid int) {
	_, err := database.Exec("UPDATE users SET session = ?, sessionEXP = ? WHERE id = ?", session, expire, userid)

	if err != nil {
		panic(err)
	}
}

func UpdateEventParticipant(eventId int, userId int, going bool) {
	_, err := database.Exec("UPDATE eventParticipants SET going = ? WHERE eventId=? AND userId=?", going, eventId, userId)

	if err != nil {
		panic(err)
	}
}
