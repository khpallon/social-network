package database

func CheckFollowRequest(followerId int, followedId int) (bool, error) {
	row, err := database.Query("SELECT id FROM followRequests WHERE followerId=? AND followedId=?;", followerId, followedId)
	if err != nil {
		row.Close()
		return false, nil
	}
	if row.Next() {
		row.Close()
		return true, nil
	}
	row.Close()
	return false, nil
}

func CheckFollow(followerId int, followedId int) (bool, error) {

	row, err := database.Query("SELECT id FROM follows WHERE followerId=? AND followedId=?;", followerId, followedId)
	if err != nil {
		row.Close()
		return false, nil
	}
	if row.Next() {
		row.Close()
		return true, nil
	}
	row.Close()
	return false, nil
}

func CheckGroupMember(groupId int, userId int) (bool, error) {

	row, err := database.Query("SELECT id FROM groupMembers WHERE groupId=? AND userId=?;", groupId, userId)
	if err != nil {
		row.Close()
		return false, nil
	}
	if row.Next() {
		row.Close()
		return true, nil
	}
	row.Close()
	return false, nil
}

func CheckGroupInvite(groupId int, userId int) (bool, error) {
	row, err := database.Query("SELECT id FROM groupInvites WHERE groupId=? AND userId=?;", groupId, userId)
	if err != nil {
		row.Close()
		return false, nil
	}
	if row.Next() {
		row.Close()
		return true, nil
	}
	row.Close()
	return false, nil
}

func CheckPostViewer(postId int, userId int) (bool, error) {
	row, err := database.Query("SELECT id FROM postViewers WHERE postId=? AND userId=?;", postId, userId)
	if err != nil {
		row.Close()
		return false, nil
	}
	if row.Next() {
		row.Close()
		return true, nil
	}
	row.Close()
	return false, nil
}
