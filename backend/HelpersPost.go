package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"tempsoc/database"
	"time"
)

var lastCreatedPostID string

func checkFileType(file io.Reader, mimeType string) bool {
	switch mimeType {
	case "image/png":
		expectedMagic := []byte{137, 80, 78, 71, 13, 10, 26, 10}
		return checkMagicBytes(file, expectedMagic)
	case "image/jpeg":
		expectedMagic := []byte{255, 216}
		return checkMagicBytes(file, expectedMagic)
	case "image/gif":
		expectedMagic := []byte{71, 73, 70, 56}
		return checkMagicBytes(file, expectedMagic)
	default:
		return false
	}
}

func checkMagicBytes(file io.Reader, expectedMagic []byte) bool {
	actualMagic := make([]byte, len(expectedMagic))

	_, err := file.Read(actualMagic)
	if err != nil {
		return false
	}

	return bytes.Equal(actualMagic, expectedMagic)
}

func createPost(userId int, data createPostData, fileHeader *multipart.FileHeader) (string, bool) {
	if userId == -1 {
		return "Not logged in", false
	}

	createdAt := time.Now().UnixMilli()
	if data.GroupId != -1 {
		inGroup, _ := database.CheckGroupMember(data.GroupId, userId)
		if !inGroup {
			data.GroupId = -1
		}
	}
	imagePath := ""
	if data.ImageExists {
		imagePath = filepath.Ext(fileHeader.Filename)
	}
	post := database.Post{
		Title:      data.Title,
		Body:       data.Body,
		UserId:     userId,
		GroupId:    data.GroupId,
		Visibility: data.Visibility,
		ImagePath:  imagePath,
		CreatedAt:  createdAt,
	}
	id, err := database.InsertPost(post)
	if err != nil {
		fmt.Println(err)
		return "Error creating post", false
	}

	if data.ImageExists {
		file, err := fileHeader.Open()
		if err != nil {
			fmt.Println(err)
			return "Error opening file", false
		}
		defer file.Close()

		fileBytes, err := ioutil.ReadAll(file)
		if err != nil {
			fmt.Println(err)
			return "Error reading file", false
		}
		filename := strconv.Itoa(id) + filepath.Ext(fileHeader.Filename)
		filePath := filepath.Join("..", "frontend", "images", "post", filename)

		err = ioutil.WriteFile(filePath, fileBytes, 0644)
		if err != nil {
			fmt.Println(err)
			return "Error saving file", false
		}
	}

	if post.Visibility == 2 {
		for _, v := range data.Viewers {
			fmt.Println(v)
			database.InsertPostViewer(database.PostViewer{
				PostId: id,
				UserId: v,
			})
		}
	}
	return "Post Created", true

}

func createComment(userId int, data createCommentData, fileHeader *multipart.FileHeader) (string, bool) {
	if userId == -1 {
		return "Not logged in", false
	}
	createdAt := time.Now().UnixMilli()
	imagePath := ""
	if data.ImageExists {
		imagePath = filepath.Ext(fileHeader.Filename)
	}
	comment := database.Comment{
		Body:      data.Body,
		UserId:    userId,
		PostId:    data.PostId,
		CreatedAt: createdAt,
		ImagePath:  imagePath,
	}
	id, err := database.InsertComment(comment)
	if err != nil {
		fmt.Println(err)
		return "Error creating comment", false
	} else {
		if data.ImageExists {
			file, err := fileHeader.Open()
			if err != nil {
				fmt.Println(err)
				return "Error opening file", false
			}
			defer file.Close()
	
			fileBytes, err := ioutil.ReadAll(file)
			if err != nil {
				return "Error reading file", false
			}
			filename := strconv.Itoa(data.PostId) + strconv.Itoa(id) + filepath.Ext(fileHeader.Filename)
			filePath := filepath.Join("..", "frontend", "images", "comment", filename)
			err = ioutil.WriteFile(filePath, fileBytes, 0644)
			if err != nil {
				fmt.Println(err)
				return "Error saving file", false
			}
		}

		return "Comment Created", true
	}
}

func getPosts(userid int) string {
	posts, err := database.GetDisplayPosts(userid)
	if err != nil {
		fmt.Println(err)
	}
	blob, err := json.Marshal(posts)
	if err != nil {
		fmt.Println(err)
	}
	return string(blob)
}

func getUserPosts(userid int, authorid int) string {
	posts, _ := database.GetUserDisplayPosts(userid, authorid)
	blob, _ := json.Marshal(posts)
	return string(blob)
}

func getComments(userid int, postid int) []database.DisplayComment {
	comments, err := database.GetDisplayComments(postid, userid)
	if err != nil {
		fmt.Println(err)
	}
	return comments
}

func getPost(userid int, postid int) database.DisplayPost {
	post, err := database.GetPost(postid, userid)
	if err != nil {
		fmt.Println(err)
	}
	return post
}
