package database

func DeleteFollowRequest(followerId int, followedId int) error {
	_, err := database.Exec("DELETE FROM followRequests WHERE followerId=? AND followedId=?;", followerId, followedId)
	if err != nil {
		return err
	}
	return nil
}

func DeleteFollow(followerId int, followedId int) error {
	_, err := database.Exec("DELETE FROM follows WHERE followerId=? AND followedId=?;", followerId, followedId)
	if err != nil {
		return err
	}
	return nil
}

func DeleteGroupMember(groupId int, userId int) error {
	_, err := database.Exec("DELETE FROM groupMembers WHERE groupId=? AND userId=?;", groupId, userId)
	if err != nil {
		return err
	}
	return nil
}

func DeleteSession(id int) error {
	_, err := database.Exec("DELETE FROM sessions WHERE id=?;", id)
	if err != nil {
		return err
	}
	return nil
}

func DeleteGroupInvite(groupid int, userid int) error {
	_, err := database.Exec("DELETE FROM groupInvites WHERE groupId=? AND userId=?;", groupid, userid)
	if err != nil {
		return err
	}
	return nil
}
