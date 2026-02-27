package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"tempsoc/database"

	"golang.org/x/crypto/bcrypt"
)

func registerHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		fmt.Println("Error parsing multipart form:", err)
		http.Error(w, "Error parsing multipart form", http.StatusBadRequest)
		return
	}
	data := registerData{}
		
	data.Email = r.FormValue("email")
	data.Nickname = r.FormValue("nickname")
	data.FirstName = r.FormValue("firstName")
	data.LastName = r.FormValue("lastName")
	data.Password = r.FormValue("password")
	data.DateOfBirth = r.FormValue("age")
	data.About = r.FormValue("about")
	data.ImageExists = true

	w.Header().Set("Content-Type", "application/json")

	file, header, err := r.FormFile("images")
	if err != nil {
		data.ImageExists = false
	}
	if data.ImageExists {

		defer file.Close()
	}

	msg, _ := registerUser(data, header)
	fmt.Fprintf(w, string(msg))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}
	data := loginData{}
	err = json.Unmarshal(respBytes, &data)
	w.Header().Set("Content-Type", "application/json")
	msg, session := loginUser(data)
	fmt.Fprintf(w, "{\"message\":\"%s\",\"session\":\"%s\"}", msg, session)
}

func currentUserHandler(w http.ResponseWriter, r *http.Request) {
	_, id := checkSession(r)
	fmt.Fprint(w, strconv.Itoa(id))
}

func checkSession(r *http.Request) (bool, int) {
	cookie, err := r.Cookie("session")
	if err != nil {
		fmt.Println(err)
		return false, -1
	}
	sessionString := cookie.Value
	sessionParts := strings.Split(sessionString, ":")
	userId, err := strconv.Atoi(sessionParts[0])
	if err != nil {
		fmt.Println(err)
		return false, -1
	}
	sessionId, err := strconv.Atoi(sessionParts[1])
	if err != nil {
		fmt.Println(err)
		return false, -1
	}
	err, session := database.GetSession(userId, sessionId)
	if err != nil {
		fmt.Println(err)
		return false, -1
	}

	if bcrypt.CompareHashAndPassword(session.SessionHash, []byte(sessionParts[2])) == nil {
		return true, userId
	} else {
	}

	return false, -1

}

func getUserDataHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}
	id := -1
	err = json.Unmarshal(respBytes, &id)
	users := getUserData(id, userid)
	blob, _ := json.Marshal(users)
	fmt.Fprintf(w, string(blob))
}

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := getUsers()
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, users)
}

func setPublicHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	if userid != -1 {
		var isPublic int
		err = json.Unmarshal(respBytes, &isPublic)
		database.UpdateUserPublicState(userid, isPublic == 1)
	}

	fmt.Fprintf(w, "")
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return
	}
	sessionString := cookie.Value
	sessionParts := strings.Split(sessionString, ":")
	userId, err := strconv.Atoi(sessionParts[0])
	if err != nil {
		return
	}
	sessionId, err := strconv.Atoi(sessionParts[1])
	if err != nil {
		return
	}
	err, session := database.GetSession(userId, sessionId)
	if err != nil {
		return
	}

	if bcrypt.CompareHashAndPassword(session.SessionHash, []byte(sessionParts[2])) == nil {
		database.DeleteSession(session.Id)
	}
	fmt.Fprint(w, "")
}
