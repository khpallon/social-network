package main

import "tempsoc/database"

type respondFollowRequestData struct {
	FollowerID int
	Accept     bool
}

type followStatusData struct {
	Outgoing int
	Incoming int
}

func CheckFollowStatus(userid int, followed int) followStatusData {
	data := followStatusData{}

	followOut, _ := database.CheckFollow(userid, followed)
	requestOut, _ := database.CheckFollowRequest(userid, followed)

	followIn, _ := database.CheckFollow(followed, userid)
	requestIn, _ := database.CheckFollowRequest(followed, userid)

	if followOut {
		data.Outgoing = 2
	} else if requestOut {
		data.Outgoing = 1
	} else {
		data.Outgoing = 0
	}

	if followIn {
		data.Incoming = 2
	} else if requestIn {
		data.Incoming = 1
	} else {
		data.Incoming = 0
	}

	return data
}

func attemptFollow(followerId int, followedId int) {
	followed := database.GetUserById(followedId)
	if followed.Public {
		follow(followerId, followedId)
	} else {
		followRequest(followerId, followedId)
	}
}

func follow(followerId int, followedId int) {
	follows, _ := database.CheckFollow(followerId, followedId)
	requests, _ := database.CheckFollowRequest(followerId, followedId)
	if follows {
		return
	}
	if requests {
		database.DeleteFollowRequest(followerId, followedId)
	}
	database.InsertFollow(followerId, followedId)
}

func unfollow(followerId int, followedId int) {
	database.DeleteFollow(followerId, followedId)
	database.DeleteFollowRequest(followerId, followedId)
}

func followRequest(followerId int, followedId int) {
	follows, _ := database.CheckFollow(followerId, followedId)
	requests, _ := database.CheckFollowRequest(followerId, followedId)
	if follows || requests {
		return
	}
	database.InsertFollowRequest(followerId, followedId)
}

func respondFollowRequest(userId int, followerId int, accepted bool) {
	follows, _ := database.CheckFollow(followerId, userId)
	requests, _ := database.CheckFollowRequest(followerId, userId)
	if requests {
		database.DeleteFollowRequest(followerId, userId)
		if follows {
			return
		}
		if accepted {
			database.InsertFollow(followerId, userId)
		}
	}
}
