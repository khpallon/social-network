package main

import (
	"fmt"
	"net/http"
	"tempsoc/database"
)

func main() {
	database.Initialize()
	http.HandleFunc("/api/register", registerHandler)
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/logout", logoutHandler)
	http.HandleFunc("/api/currentuser", currentUserHandler)
	http.HandleFunc("/api/getuserdata", getUserDataHandler)
	http.HandleFunc("/api/getusers", getUsersHandler)
	http.HandleFunc("/api/setpublic", setPublicHandler)

	http.HandleFunc("/api/getposts", getPostsHandler)
	http.HandleFunc("/api/getcomments", getCommentsHandler)
	http.HandleFunc("/api/createpost", createPostHandler)
	http.HandleFunc("/api/createcomment", createCommentHandler)
	http.HandleFunc("/api/getpost", getPostHandler)
	http.HandleFunc("/api/getuserposts", getUserPostsHandler)

	http.HandleFunc("/api/follow", followHandler)
	http.HandleFunc("/api/unfollow", unfollowHandler)
	http.HandleFunc("/api/followstatus", followStatusHandler)
	http.HandleFunc("/api/getfollowers", getFollowersHandler)
	http.HandleFunc("/api/getfollowing", getFollowingHandler)
	http.HandleFunc("/api/getfollowrequests", getFollowRequestsHandler)
	http.HandleFunc("/api/respondfollowrequest", respondFollowRequestHandler)

	http.HandleFunc("/api/creategroup", createGroupHandler)
	http.HandleFunc("/api/getgroups", getGroupsHandler)
	http.HandleFunc("/api/getgroup", getGroupHandler)
	http.HandleFunc("/api/getgroupmembers", getGroupMembersHandler)
	http.HandleFunc("/api/getgroupinvites", getGroupInvitesHandler)
	http.HandleFunc("/api/getsentgroupinvites", getSentGroupInvitesHandler)
	http.HandleFunc("/api/getgrouprequests", getGroupRequestsHandler)
	http.HandleFunc("/api/invitetogroup", inviteToGroupHandler)
	http.HandleFunc("/api/cancelgroupinvite", inviteToGroupHandler)
	http.HandleFunc("/api/joingroup", joinGroupHandler)
	http.HandleFunc("/api/getgroupstatus", getGroupStatusHandler)
	http.HandleFunc("/api/leavegroup", leaveGroupHandler)
	http.HandleFunc("/api/getgroupposts", getGroupPostsHandler)

	http.HandleFunc("/api/createevent", createEventHandler)
	http.HandleFunc("/api/getevents", getEventsHandler)
	http.HandleFunc("/api/getgroupevents", getGroupEventsHandler)
	http.HandleFunc("/api/getevent", getEventHandler)
	http.HandleFunc("/api/geteventparticipants", getEventParticipantsHandler)
	http.HandleFunc("/api/geteventparticipantstatus", getEventParticipantStatusHandler)
	http.HandleFunc("/api/participateevent", participateEventHandler)

	http.HandleFunc("/api/getprivatemessages", getPrivateMessagesHandler)
	http.HandleFunc("/api/getgroupmessages", getGroupMessagesHandler)
	http.HandleFunc("/api/chat", chatHandler)

	http.HandleFunc("/api/getnotifications", getNotificationsHandler)

	fmt.Println("Starting server at - http://localhost:8080/")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
		fmt.Println("\rServer just straight up crashed yo...")
	}
}
