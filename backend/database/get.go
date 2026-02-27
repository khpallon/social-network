package database

import "fmt"

func GetUserById(id int) User {
	row, err := database.Query("SELECT * FROM users WHERE id=?", id)
	if err != nil {
		panic(err)
	}
	user := User{}

	row.Next()
	row.Scan(&user.Id, &user.Nickname, &user.Email, &user.Passwordhash, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Image, &user.About, &user.Public, &user.CreatedAt)

	row.Close()
	return user
}

func GetUserByEmail(email string) (User, bool) {
	row, err := database.Query("SELECT * FROM users WHERE email=?", email)
	if err != nil {
		panic(err)
	}
	user := User{}
	exists := false
	if row.Next() {
		exists = true
		row.Scan(&user.Id, &user.Nickname, &user.Email, &user.Passwordhash, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Image, &user.About, &user.Public, &user.CreatedAt)
	}
	row.Close()
	return user, exists
}

func GetUserByNickname(nickname string) (User, bool) {
	row, err := database.Query("SELECT * FROM users WHERE nickname=?", nickname)
	if err != nil {
		panic(err)
	}
	user := User{}
	exists := false
	if row.Next() {
		exists = true
		row.Scan(&user.Id, &user.Nickname, &user.Email, &user.Passwordhash, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Image, &user.About, &user.Public, &user.CreatedAt)
	}
	row.Close()
	return user, exists
}

func GetUserSessions(userId int) (error, []Session) {
	row, err := database.Query("SELECT * FROM sessions WHERE userId=?", userId)
	if err != nil {
		return err, []Session{}
	}
	sessions := []Session{}
	for row.Next() {
		session := Session{}
		row.Scan(&session.Id, &session.UserId, &session.SessionHash, &session.CreatedAt)
		sessions = append(sessions, session)
	}
	row.Close()
	return nil, sessions
}

func GetSession(userId int, id int) (error, Session) {
	row, err := database.Query("SELECT * FROM sessions WHERE userId=? AND id=?", userId, id)
	if err != nil {
		return err, Session{}
	}

	row.Next()
	session := Session{}
	row.Scan(&session.Id, &session.UserId, &session.SessionHash, &session.CreatedAt)

	row.Close()
	return nil, session
}

func GetDisplayPosts(userid int) ([]DisplayPost, error) {
	row, err := database.Query(
		`SELECT p.id, p.title, p.body, u.id, p.groupId, p.createdAt, u.nickname, u.firstName, u.lastName, u.image, p.visibility, u.public
 FROM posts p
 INNER JOIN users u ON (u.id = p.userId)`)
	if err != nil {
		return []DisplayPost{}, err
	}
	posts := []DisplayPost{}
	for row.Next() {
		post := DisplayPost{}
		visibility := 0
		public := false

		row.Scan(&post.Id, &post.Title, &post.Body, &post.UserId, &post.GroupId, &post.CreatedAt, &post.UserNickname, &post.UserFirstName, &post.UserLastName, &post.UserImage, &visibility, &public)
		follows, _ := CheckFollow(userid, post.UserId)
		creator := (userid == post.UserId)
		inGroup := true
		viewer, _ := CheckPostViewer(post.Id, userid)
		if post.GroupId != -1 {
			group, _ := GetGroup(post.GroupId)
			post.GroupName = group.Title
			inGroup, _ = CheckGroupMember(post.GroupId, userid)
		}

		if (((public && visibility == 0) || (visibility != 2 && follows) || (visibility == 2 && viewer)) && inGroup) || creator {
			posts = append(posts, post)
		}
	}
	row.Close()
	return posts, nil
}

func GetUserDisplayPosts(userid int, authorid int) ([]DisplayPost, error) {
	row, err := database.Query(
		`SELECT p.id, p.title, p.body, p.userId, p.groupId, p.createdAt, u.nickname, u.firstName, u.lastName, u.image, p.visibility, u.public
 FROM posts p
 INNER JOIN users u ON (u.id = p.userId)
 WHERE p.userId=?`, authorid)
	if err != nil {
		return []DisplayPost{}, err
	}
	posts := []DisplayPost{}

	for row.Next() {
		post := DisplayPost{}
		visibility := 0
		public := false

		row.Scan(&post.Id, &post.Title, &post.Body, &post.UserId, &post.GroupId, &post.CreatedAt, &post.UserNickname, &post.UserFirstName, &post.UserLastName, &post.UserImage, &visibility, &public)
		follows, err := CheckFollow(userid, post.UserId)
		if err != nil {
			continue
		}
		creator := (userid == post.UserId)
		inGroup := true
		if post.GroupId != -1 {
			group, _ := GetGroup(post.GroupId)
			post.GroupName = group.Title
			inGroup, _ = CheckGroupMember(post.GroupId, userid)
		}

		if (((public && visibility == 0) || (visibility != 2 && follows)) && inGroup) || creator {
			posts = append(posts, post)
		}
	}
	row.Close()
	return posts, nil
}

func GetGroupDisplayPosts(userid int, groupid int) ([]DisplayPost, error) {
	row, err := database.Query(
		`SELECT p.id, p.title, p.body, p.userId, p.groupId, p.createdAt, u.nickname, u.firstName, u.lastName, u.image, p.visibility, u.public
 FROM posts p
 INNER JOIN users u ON (u.id = p.userId)
 WHERE p.groupId=?`, groupid)
	if err != nil {
		return []DisplayPost{}, err
	}
	posts := []DisplayPost{}

	for row.Next() {
		post := DisplayPost{}
		visibility := 0
		public := false

		row.Scan(&post.Id, &post.Title, &post.Body, &post.UserId, &post.GroupId, &post.CreatedAt, &post.UserNickname, &post.UserFirstName, &post.UserLastName, &post.UserImage, &visibility, &public)
		follows, err := CheckFollow(userid, post.UserId)

		if err != nil {
			continue
		}
		creator := (userid == post.UserId)
		inGroup := true
		viewer, _ := CheckPostViewer(post.Id, userid)
		if post.GroupId != -1 {
			group, _ := GetGroup(post.GroupId)
			post.GroupName = group.Title
			inGroup, _ = CheckGroupMember(post.GroupId, userid)
		}

		if (((public && visibility == 0) || (visibility != 2 && follows) || (visibility == 2 && viewer)) && inGroup) || creator {
			posts = append(posts, post)
		}
	}
	row.Close()
	return posts, nil
}

func GetPost(id int, userid int) (DisplayPost, error) {
	row, err := database.Query(
		`SELECT p.id, p.title, p.body, p.userId, p.groupId, p.createdAt, u.nickname, u.firstName, u.lastName, u.image, p.visibility, u.public
 FROM posts p
 INNER JOIN users u ON (u.id = p.userId)
 WHERE p.id=?`, id)
	if err != nil {
		return DisplayPost{}, err
	}
	row.Next()
	post := DisplayPost{}
	visibility := 0
	public := false

	row.Scan(&post.Id, &post.Title, &post.Body, &post.UserId, &post.GroupId, &post.CreatedAt, &post.UserNickname, &post.UserFirstName, &post.UserLastName, &post.UserImage, &visibility, &public)
	follows, err := CheckFollow(userid, post.UserId)
	if err != nil {
		fmt.Println(err)
	}
	creator := (userid == post.UserId)
	inGroup := true
	if post.GroupId != -1 {
		group, _ := GetGroup(post.GroupId)
		post.GroupName = group.Title
		inGroup, _ = CheckGroupMember(post.GroupId, userid)
	}
	row.Close()
	viewer, _ := CheckPostViewer(post.Id, userid)
	if ((public && visibility == 0) || (visibility != 2 && follows) || (visibility == 2 && viewer)) && inGroup || creator {
		return post, nil
	} else {
		return DisplayPost{Id: -1}, nil
	}
}

func GetDisplayComments(postid int, userid int) ([]DisplayComment, error) {
	post, _ := GetPost(postid, userid)
	if post.CreatedAt == 0 {
		return []DisplayComment{}, nil
	}
	row, err := database.Query(
		`SELECT p.id, p.body, p.userId, p.postId, p.createdAt, u.nickname, u.firstName, u.lastName, u.image
 FROM comments p
 INNER JOIN users u ON (u.id = P.userId)
 WHERE p.postId=?`, postid)
	if err != nil {
		return []DisplayComment{}, err
	}
	posts := []DisplayComment{}
	for row.Next() {
		post := DisplayComment{}
		row.Scan(&post.Id, &post.Body, &post.UserId, &post.PostId, &post.CreatedAt, &post.UserNickname, &post.UserFirstName, &post.UserLastName, &post.UserImage)
		posts = append(posts, post)
	}
	row.Close()
	return posts, nil
}

func GetAllUsers() ([]ShortDisplayUser, error) {
	row, err := database.Query("SELECT id, nickname, firstName, lastName, image, public FROM users")
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}

func GetAllGroups(userid int) ([]DisplayGroup, error) {
	row, err := database.Query("SELECT * FROM groups")
	if err != nil {
		return []DisplayGroup{}, err
	}
	groups := []DisplayGroup{}
	for row.Next() {
		group := DisplayGroup{}
		row.Scan(&group.Id, &group.CreatorId, &group.Title, &group.Description)
		member, _ := CheckGroupMember(group.Id, userid)
		if member {
			group.Status = 3
		} else {
			status, _ := GetGroupInviteStatus(userid, group.Id)
			group.Status = status
		}
		groups = append(groups, group)
	}
	row.Close()
	return groups, nil
}

func GetGroupMembers(groupid int) ([]ShortDisplayUser, error) {
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public
 FROM groupMembers m
 INNER JOIN users u ON (u.id = m.userId)
 WHERE m.groupId=?`, groupid)
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}

func GetFollowers(userid int) ([]ShortDisplayUser, error) {
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public
 FROM follows f
 INNER JOIN users u ON (u.id = f.followerId)
 WHERE f.followedId=?`, userid)
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}

func GetFollowing(userid int) ([]ShortDisplayUser, error) {
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public
 FROM follows f
 INNER JOIN users u ON (u.id = f.followedId)
 WHERE f.followerId=?`, userid)
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}

func GetFollowRequests(userid int) ([]ShortDisplayUser, error) {
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public
 FROM followRequests f
 INNER JOIN users u ON (u.id = f.followerId)
 WHERE f.followedId=?`, userid)
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}

func GetGroup(id int) (Group, error) {
	row, err := database.Query("SELECT * FROM groups WHERE id=?", id)
	if err != nil {
		return Group{}, err
	}

	row.Next()
	group := Group{}
	row.Scan(&group.Id, &group.CreatorId, &group.Title, &group.Description)

	row.Close()
	return group, nil
}

func GetGroupRequests(userid int, groupid int) ([]ShortDisplayUser, error) {
	group, _ := GetGroup(groupid)
	if group.CreatorId != userid {
		return []ShortDisplayUser{}, nil
	}
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public
 FROM groupInvites g
 INNER JOIN users u ON (u.id = g.userId)
 WHERE g.groupId=? AND g.request=?`, groupid, true)
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}

func GetGroupInvites(userid int) ([]Group, error) {
	row, err := database.Query(
		`SELECT g.id, g.creatorId, g.title, g.description
 FROM groupInvites i
 INNER JOIN groups g ON (g.id = i.groupId)
 WHERE i.userId=? AND i.request=?`, userid, false)
	if err != nil {
		return []Group{}, err
	}
	groups := []Group{}
	for row.Next() {
		group := Group{}
		row.Scan(&group.Id, &group.CreatorId, &group.Title, &group.Description)
		groups = append(groups, group)
	}
	row.Close()
	return groups, nil

}

func GetGroupInviteStatus(userid int, groupid int) (int, error) {
	row, err := database.Query("SELECT request FROM groupInvites WHERE groupId=? AND userId=?", groupid, userid)
	if err != nil {
		return 0, err
	}

	status := 0
	if row.Next() {
		request := false
		row.Scan(&request)
		if request {
			status = 1
		} else {
			status = 2
		}
	}

	row.Close()
	return status, nil
}

func GetGroupEvents(userid int, groupid int) ([]DisplayEvent, error) {
	inGroup, _ := CheckGroupMember(groupid, userid)
	if !inGroup {
		return []DisplayEvent{}, nil
	}
	row, err := database.Query(
		`SELECT e.id, e.groupId, g.title, e.creatorId, u.nickname, u.firstName, u.lastName, u.image, e.title, e.description, e.eventTime
 FROM events e
 INNER JOIN users u ON (u.id = e.creatorId)
 INNER JOIN groups g ON (g.id = e.groupId)
 WHERE e.groupId=?`, groupid)
	if err != nil {
		return []DisplayEvent{}, err
	}
	events := []DisplayEvent{}

	for row.Next() {
		event := DisplayEvent{}
		row.Scan(&event.Id, &event.GroupId, &event.GroupName, &event.CreatorId, &event.CreatorNickname, &event.CreatorFirstName, &event.CreatorLastName, &event.CreatorImage, &event.Title, &event.Description, &event.EventTime)
		going, notgoing, _ := GetEventParticipantCount(event.Id)
		event.Going = going
		event.NotGoing = notgoing
		imgoing, exists, _ := GetEventParticipantStatus(userid, event.Id)
		status := 0
		if exists {
			status = 1
			if imgoing {
				status = 2
			}
		}
		event.Status = status
		events = append(events, event)
	}
	row.Close()
	return events, nil
}

func GetGroupEvent(userid int, eventid int) (DisplayEvent, error) {
	row, err := database.Query(
		`SELECT e.id, e.groupId, g.title, e.creatorId, u.nickname, u.firstName, u.lastName, u.image, e.title, e.description, e.eventTime
 FROM events e
 INNER JOIN users u ON (u.id = e.creatorId)
 INNER JOIN groups g ON (g.id = e.groupId)
 WHERE e.id=?`, eventid)
	if err != nil {
		return DisplayEvent{}, err
	}

	row.Next()
	event := DisplayEvent{}
	row.Scan(&event.Id, &event.GroupId, &event.GroupName, &event.CreatorId, &event.CreatorNickname, &event.CreatorFirstName, &event.CreatorLastName, &event.CreatorImage, &event.Title, &event.Description, &event.EventTime)
	inGroup, _ := CheckGroupMember(event.GroupId, userid)
	if !inGroup {
		return DisplayEvent{}, nil
	}
	going, notgoing, _ := GetEventParticipantCount(event.Id)
	event.Going = going
	event.NotGoing = notgoing
	row.Close()
	imgoing, exists, _ := GetEventParticipantStatus(userid, event.Id)
	status := 0
	if exists {
		status = 1
		if imgoing {
			status = 2
		}
	}
	event.Status = status
	return event, nil
}

func GetAllEvents(userid int) ([]DisplayEvent, error) {

	row, err := database.Query(
		`SELECT e.id, e.groupId, g.title, e.creatorId, u.nickname, u.firstName, u.lastName, u.image, e.title, e.description, e.eventTime
 FROM events e
 INNER JOIN users u ON (u.id = e.creatorId)
 INNER JOIN groups g ON (g.id = e.groupId)`)
	if err != nil {
		return []DisplayEvent{}, err
	}
	events := []DisplayEvent{}

	for row.Next() {
		event := DisplayEvent{}
		row.Scan(&event.Id, &event.GroupId, &event.GroupName, &event.CreatorId, &event.CreatorNickname, &event.CreatorFirstName, &event.CreatorLastName, &event.CreatorImage, &event.Title, &event.Description, &event.EventTime)
		inGroup, _ := CheckGroupMember(event.GroupId, userid)
		if inGroup {
			going, notgoing, _ := GetEventParticipantCount(event.Id)
			event.Going = going
			event.NotGoing = notgoing
			imgoing, exists, _ := GetEventParticipantStatus(userid, event.Id)
			status := 0
			if exists {
				status = 1
				if imgoing {
					status = 2
				}
			}
			event.Status = status
			events = append(events, event)
		}
	}
	row.Close()

	return events, nil
}

func GetEventParticipants(userid int, eventid int) ([]ShortDisplayUser, []ShortDisplayUser, error) {
	event, _ := GetGroupEvent(userid, eventid)
	if event == (DisplayEvent{}) {
		return []ShortDisplayUser{}, []ShortDisplayUser{}, nil
	}
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public, e.going
 FROM eventParticipants e
 INNER JOIN users u ON (u.id = e.userId)
 WHERE e.eventId=?`, eventid)
	if err != nil {
		return []ShortDisplayUser{}, []ShortDisplayUser{}, err
	}
	goers := []ShortDisplayUser{}
	stayers := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		going := false
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public, &going)
		if going {
			goers = append(goers, user)
		} else {
			stayers = append(stayers, user)
		}

	}
	row.Close()
	return goers, stayers, nil
}

func GetEventParticipantCount(eventid int) (int, int, error) {
	row, err := database.Query(
		`SELECT going
 FROM eventParticipants
 WHERE eventId=?`, eventid)
	if err != nil {
		return -1, -1, err
	}
	yes := 0
	no := 0
	for row.Next() {
		going := false
		row.Scan(&going)
		if going {
			yes += 1
		} else {
			no += 1
		}
	}
	row.Close()
	return yes, no, nil
}

func GetEventParticipantStatus(userid int, eventid int) (bool, bool, error) {
	row, err := database.Query(
		`SELECT going
 FROM eventParticipants
 WHERE eventId=? AND userId=?`, eventid, userid)
	if err != nil {
		return false, false, err
	}
	exists := false
	if row.Next() {
		exists = true
	}
	going := false
	row.Scan(&going)

	row.Close()
	return going, exists, nil
}

func GetUserMessages(userid int, otherid int) ([]PrivateMessage, error) {
	row, err := database.Query(
		`SELECT * FROM privateMessages
 WHERE (senderId=? AND recieverId=?)
 OR (senderId=? AND recieverId=?)`, userid, otherid, otherid, userid)
	if err != nil {
		return []PrivateMessage{}, err
	}

	messages := []PrivateMessage{}
	for row.Next() {
		message := PrivateMessage{}
		row.Scan(&message.Id, &message.SenderId, &message.ReceiverId, &message.Message)
		messages = append(messages, message)

	}
	row.Close()
	return messages, nil
}

func GetGroupMessages(userid int, groupid int) ([]GroupMessage, error) {
	inGroup, _ := CheckGroupMember(groupid, userid)
	if !inGroup {
		return []GroupMessage{}, nil
	}
	row, err := database.Query(
		`SELECT * FROM groupMessages
 WHERE groupId=?`, groupid)
	if err != nil {
		return []GroupMessage{}, err
	}

	messages := []GroupMessage{}
	for row.Next() {
		message := GroupMessage{}
		row.Scan(&message.Id, &message.SenderId, &message.GroupId, &message.Message)
		messages = append(messages, message)

	}
	row.Close()
	return messages, nil
}

func GetSentGroupInvites(userid int, groupid int) ([]ShortDisplayUser, error) {
	inGroup, _ := CheckGroupMember(groupid, userid)
	if !inGroup {
		return []ShortDisplayUser{}, nil
	}
	row, err := database.Query(
		`SELECT u.id, u.nickname, u.firstName, u.lastName, u.image, u.public
 FROM groupInvites g
 INNER JOIN users u ON (u.id = g.userId)
 WHERE g.groupId=? AND g.request=?`, groupid, false)
	if err != nil {
		return []ShortDisplayUser{}, err
	}
	users := []ShortDisplayUser{}
	for row.Next() {
		user := ShortDisplayUser{}
		row.Scan(&user.Id, &user.Nickname, &user.FirstName, &user.LastName, &user.Image, &user.Public)
		users = append(users, user)
	}
	row.Close()
	return users, nil
}
