package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tempsoc/database"
)

func followHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	if userid != -1 {
		var followedId int
		err = json.Unmarshal(respBytes, &followedId)
		if err == nil {
			attemptFollow(userid, followedId)
		}
	}

	fmt.Fprintf(w, "")
}

func unfollowHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	if userid != -1 {
		var followedId int
		err = json.Unmarshal(respBytes, &followedId)
		if err == nil {
			unfollow(userid, followedId)
		}
	}

	fmt.Fprintf(w, "")
}

func getFollowersHandler(w http.ResponseWriter, r *http.Request) {
	//_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)

	users, _ := database.GetFollowers(id)
	blob, _ := json.Marshal(users)
	fmt.Fprintf(w, string(blob))
}

func getFollowingHandler(w http.ResponseWriter, r *http.Request) {
	//_, userid := checkSession(r)

	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)

	users, _ := database.GetFollowing(id)
	blob, _ := json.Marshal(users)
	fmt.Fprintf(w, string(blob))
}

func getFollowRequestsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)

	users, _ := database.GetFollowRequests(userid)
	blob, _ := json.Marshal(users)
	fmt.Fprintf(w, string(blob))
}

func respondFollowRequestHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	if userid != -1 {
		data := respondFollowRequestData{}
		err = json.Unmarshal(respBytes, &data)
		if err != nil {
			fmt.Println(err)
		} else {
			respondFollowRequest(userid, data.FollowerID, data.Accept)
		}

	}

	fmt.Fprintf(w, "")
}

func followStatusHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data := CheckFollowStatus(userid, id)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}
