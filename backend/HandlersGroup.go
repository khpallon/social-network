package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tempsoc/database"
)

func getGroupsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data, _ := database.GetAllGroups(userid)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func createGroupHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	data := createGroupData{}
	err = json.Unmarshal(respBytes, &data)
	res := createGroup(userid, data)

	fmt.Fprintf(w, res)
}

func getGroupMembersHandler(w http.ResponseWriter, r *http.Request) {
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)

	users, _ := database.GetGroupMembers(id)
	blob, _ := json.Marshal(users)
	fmt.Fprintf(w, string(blob))
}

func getGroupPostsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)

	posts, _ := database.GetGroupDisplayPosts(userid, id)
	blob, _ := json.Marshal(posts)
	fmt.Fprintf(w, string(blob))
}

func getGroupInvitesHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)

	data, _ := database.GetGroupInvites(userid)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func getGroupRequestsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data, _ := database.GetGroupRequests(userid, id)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func getSentGroupInvitesHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data, _ := database.GetSentGroupInvites(userid, id)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func inviteToGroupHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	data := inviteToGroupData{}
	err = json.Unmarshal(respBytes, &data)
	if err != nil {
		fmt.Println(err)
	}
	inviteToGroup(userid, data.GroupId, data.UserId, data.Accept)
	fmt.Fprint(w, "")
}

func cancelGroupInviteHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	data := cancelInviteData{}
	err = json.Unmarshal(respBytes, &data)
	if err != nil {
		fmt.Println(err)
	}
	cancelGroupInvite(userid, data)
	fmt.Fprint(w, "")
}

func joinGroupHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	groupid := -1
	err = json.Unmarshal(respBytes, &groupid)
	if err != nil {
		return
	}
	joinGroup(userid, groupid)
	fmt.Fprint(w, "")

}

func getGroupStatusHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	groupid := -1
	err = json.Unmarshal(respBytes, &groupid)
	member, _ := database.CheckGroupMember(groupid, userid)
	if member {
		fmt.Fprint(w, 3)
	} else {
		status, _ := database.GetGroupInviteStatus(userid, groupid)
		fmt.Fprint(w, status)
	}
}

func leaveGroupHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	groupid := -1
	err = json.Unmarshal(respBytes, &groupid)
	database.DeleteGroupInvite(groupid, userid)
	database.DeleteGroupMember(groupid, userid)
	fmt.Fprint(w, "")
}

func getGroupHandler(w http.ResponseWriter, r *http.Request) {
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data, _ := database.GetGroup(id)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}
