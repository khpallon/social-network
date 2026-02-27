package database

func InsertUser(user User) (error, int) {
	res, err := database.Exec("INSERT INTO users VALUES(NULL,?,?,?,?,?,?,?,?,?,?);", user.Nickname, user.Email, user.Passwordhash, user.FirstName, user.LastName, user.DateOfBirth, user.Image, user.About, user.Public, user.CreatedAt)
	if err != nil {
		return err, 0
	}

	id, _ := res.LastInsertId()
	return nil, int(id)
}

func InsertSession(session Session) (int, error) {
	res, err := database.Exec("INSERT INTO sessions VALUES(NULL,?,?,?);", session.UserId, session.SessionHash, session.CreatedAt)
	if err != nil {
		return -1, err
	}
	lid, err := res.LastInsertId()
	if err != nil {
		return -1, err
	}
	return int(lid), nil
}

func InsertPost(post Post) (int, error) {
	res, err := database.Exec("INSERT INTO posts VALUES(NULL,?,?,?,?,?,?);", post.Title, post.Body, post.UserId, post.GroupId, post.Visibility, post.CreatedAt)
	if err != nil {
		return -1, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

func InsertComment(comment Comment) (int, error) {
	res, err := database.Exec("INSERT INTO comments VALUES(NULL,?,?,?,?);", comment.Body, comment.UserId, comment.PostId, comment.CreatedAt)
	if err != nil {
		return -1, err
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

func InsertFollowRequest(followerId int, followedId int) error {
	_, err := database.Exec("INSERT INTO followRequests VALUES(NULL,?,?);", followerId, followedId)
	if err != nil {
		return err
	}
	return nil
}

func InsertFollow(followerId int, followedId int) error {
	_, err := database.Exec("INSERT INTO follows VALUES(NULL,?,?);", followerId, followedId)
	if err != nil {
		return err
	}
	return nil
}

func InsertGroup(group Group) (int, error) {
	res, err := database.Exec("INSERT INTO groups VALUES(NULL,?,?,?);", group.CreatorId, group.Title, group.Description)
	if err != nil {
		return -1, err
	}
	lid, err := res.LastInsertId()
	if err != nil {
		return -1, err
	}
	return int(lid), nil
}

func InsertGroupMember(member GroupMember) error {
	_, err := database.Exec("INSERT INTO groupMembers VALUES(NULL,?,?);", member.GroupId, member.UserId)
	if err != nil {
		return err
	}

	return nil
}

func InsertGroupInvite(invite GroupInvite) error {
	_, err := database.Exec("INSERT INTO groupInvites VALUES(NULL,?,?,?);", invite.GroupId, invite.UserId, invite.Request)
	if err != nil {
		return err
	}

	return nil
}

func InsertPostViewer(viewer PostViewer) error {
	_, err := database.Exec("INSERT INTO postViewers VALUES(NULL,?,?);", viewer.PostId, viewer.UserId)
	if err != nil {
		return err
	}

	return nil
}

func InsertEvent(event Event) error {
	_, err := database.Exec("INSERT INTO events VALUES(NULL,?,?,?,?,?);", event.GroupId, event.CreatorId, event.Title, event.Description, event.EventTime)
	if err != nil {
		return err
	}

	return nil
}

func InsertEventParticipant(participant EventParticipant) error {
	_, err := database.Exec("INSERT INTO eventParticipants VALUES(NULL,?,?,?);", participant.EventId, participant.UserId, participant.Going)
	if err != nil {
		return err
	}

	return nil
}

func InsertPrivateMessage(message PrivateMessage) error {
	_, err := database.Exec("INSERT INTO privateMessages VALUES(NULL,?,?,?);", message.SenderId, message.ReceiverId, message.Message)
	if err != nil {
		return err
	}

	return nil
}

func InsertGroupMessage(message GroupMessage) error {
	_, err := database.Exec("INSERT INTO groupMessages VALUES(NULL,?,?,?);", message.SenderId, message.GroupId, message.Message)
	if err != nil {
		return err
	}

	return nil
}
