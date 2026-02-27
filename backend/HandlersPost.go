package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type createPostData struct {
	Title       string
	Body        string
	GroupId     int
	Visibility  int
	Viewers     []int
	ImageExists bool
}

type createCommentData struct {
	Body   string
	PostId int
	ImageExists bool
}

func createPostHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		fmt.Println("Error parsing multipart form:", err)
		http.Error(w, "Error parsing multipart form", http.StatusBadRequest)
		return
	}
	data := createPostData{}

	data.Title = r.FormValue("title")
	data.Body = r.FormValue("body")
	groupid, err := strconv.ParseInt(r.FormValue("groupId"), 10, 32)
	data.GroupId = int(groupid)
	visibility, err := strconv.ParseInt(r.FormValue("visibility"), 10, 32)
	data.Visibility = int(visibility)
	data.ImageExists = true
	viewers := strings.Split(r.FormValue("viewers"), ",")
	for _, v := range viewers {
		i, _ := strconv.ParseInt(v, 10, 32)
		data.Viewers = append(data.Viewers, int(i))
	}
	w.Header().Set("Content-Type", "application/json")
	_, userid := checkSession(r)

	file, header, err := r.FormFile("images")
	if err != nil {
		data.ImageExists = false
	}
	if data.ImageExists {

		defer file.Close()
	}

	msg, success := createPost(userid, data, header)
	fmt.Fprintf(w, "{\"message\":\"%s\", \"success\":%t}", msg, success)
}

func createCommentHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		fmt.Println("Error parsing multipart form:", err)
		http.Error(w, "Error parsing multipart form", http.StatusBadRequest)
		return
	}

	data := createCommentData{}

	data.Body = r.FormValue("body")
	postId, err := strconv.ParseInt(r.FormValue("postId"), 10, 32)
	data.PostId = int(postId)
	data.ImageExists = true

	w.Header().Set("Content-Type", "application/json")
	_, userid := checkSession(r)

	file, header, err := r.FormFile("images")
	if err != nil {
		data.ImageExists = false
	}
	if data.ImageExists {

		defer file.Close()
	}

	msg, success := createComment(userid, data, header)
	fmt.Fprintf(w, "{\"message\":\"%s\", \"success\":%t}", msg, success)
}

func getPostsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)

	posts := getPosts(userid)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, posts)
}

func getCommentsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}
	var postid int
	err = json.Unmarshal(respBytes, &postid)

	comments := getComments(userid, postid)
	blob, _ := json.Marshal(comments)
	fmt.Fprintf(w, string(blob))
}

func getPostHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}
	var postid int
	err = json.Unmarshal(respBytes, &postid)

	post := getPost(userid, postid)
	blob, _ := json.Marshal(post)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, string(blob))
}

func getUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)

	posts := getUserPosts(userid, id)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, posts)
}
