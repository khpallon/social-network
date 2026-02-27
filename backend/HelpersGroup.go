package main

import (
	"fmt"
	"tempsoc/database"
)

type createGroupData struct {
	Title       string
	Description string
}

type inviteToGroupData struct {
	GroupId int
	UserId  int
	Accept  bool
}

type cancelInviteData struct {
	GroupId int
	UserId  int
}

func cancelGroupInvite(userid int, data cancelInviteData) {
	inGroup, _ := database.CheckGroupMember(data.GroupId, userid)
	if !inGroup {
		return
	}
	database.DeleteGroupInvite(data.GroupId, data.UserId)

}

func createGroup(userid int, data createGroupData) string {
	if userid == -1 {
		return "Log in pls :("
	}
	group := database.Group{
		CreatorId:   userid,
		Title:       data.Title,
		Description: data.Description,
	}
	groupid, _ := database.InsertGroup(group)
	member := database.GroupMember{
		GroupId: groupid,
		UserId:  userid,
	}
	database.InsertGroupMember(member)

	return "is ok"
}

func inviteToGroup(userid int, groupid int, inviteid int, accept bool) {
	canInvite, _ := database.CheckGroupMember(groupid, userid)
	alreadyInGroup, _ := database.CheckGroupMember(groupid, inviteid)
	inviteStatus, _ := database.GetGroupInviteStatus(inviteid, groupid)
	group, _ := database.GetGroup(groupid)
	if alreadyInGroup || !canInvite {
		return
	}
	if inviteStatus == 2 && !accept && group.CreatorId == userid {
		database.DeleteGroupInvite(groupid, inviteid)
	} else if inviteStatus == 0 && accept {
		database.InsertGroupInvite(database.GroupInvite{
			GroupId: groupid,
			UserId:  inviteid,
			Request: false,
		})
	} else if inviteStatus == 1 && group.CreatorId == userid {
		database.DeleteGroupInvite(groupid, inviteid)
		if accept {
			database.InsertGroupMember(database.GroupMember{
				GroupId: groupid,
				UserId:  inviteid,
			})
		}
	}

}

func joinGroup(userid int, groupid int) {
	alreadyInGroup, err := database.CheckGroupMember(groupid, userid)
	if err != nil {
		fmt.Println(err)
	}
	inviteStatus, err := database.GetGroupInviteStatus(userid, groupid)
	if err != nil {
		fmt.Println(err)
	}
	if alreadyInGroup || inviteStatus == 1 {
		return
	}
	if inviteStatus == 0 {
		err := database.InsertGroupInvite(database.GroupInvite{
			GroupId: groupid,
			UserId:  userid,
			Request: true,
		})
		if err != nil {
			fmt.Println(err)
		}
	} else if inviteStatus == 2 {
		database.DeleteGroupInvite(groupid, userid)
		database.InsertGroupMember(database.GroupMember{
			GroupId: groupid,
			UserId:  userid,
		})
	}

}
