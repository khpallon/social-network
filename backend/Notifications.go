package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"tempsoc/database"
)

type Notification struct {
	Message string
	Type    string
	Source  int
}

func getNotifications(userid int) []Notification {
	notifications := []Notification{}

	groups, _ := database.GetAllGroups(userid)
	followRequests, _ := database.GetFollowRequests(userid)
	groupInvites, _ := database.GetGroupInvites(userid)
	events, _ := database.GetAllEvents(userid)

	//Group requests
	for _, group := range groups {
		if group.CreatorId != userid {
			continue
		}
		groupRequests, _ := database.GetGroupRequests(userid, group.Id)
		for _, user := range groupRequests {
			notification := Notification{
				Type:    "groupRequest",
				Source:  group.Id,
				Message: fmt.Sprintf("%s %s requests to join %s", user.FirstName, user.LastName, group.Title),
			}
			notifications = append(notifications, notification)
		}
	}

	//Follow requests
	for _, user := range followRequests {
		notification := Notification{
			Type:    "followRequest",
			Source:  user.Id,
			Message: fmt.Sprintf("%s %s requests to follow you", user.FirstName, user.LastName),
		}
		notifications = append(notifications, notification)
	}

	//Group invites
	for _, group := range groupInvites {
		notification := Notification{
			Type:    "groupInvite",
			Source:  group.Id,
			Message: fmt.Sprintf("You have been invited to join %s", group.Title),
		}
		notifications = append(notifications, notification)
	}

	//Group event
	for _, event := range events {
		if event.Status != 0 {
			continue
		}
		notification := Notification{
			Type:    "groupEvent",
			Source:  event.GroupId,
			Message: fmt.Sprintf("%s has a new event: %s", event.GroupName, event.Title),
		}
		notifications = append(notifications, notification)
	}
	return notifications
}

func getNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)

	notifications := getNotifications(userid)
	data, _ := json.Marshal(notifications)
	fmt.Fprint(w, string(data))
}
