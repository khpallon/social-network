package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"tempsoc/database"
	"time"
	"io/ioutil"
	"mime/multipart"
	"path/filepath"
	"github.com/theckman/go-securerandom"
	"golang.org/x/crypto/bcrypt"
)

type registerData struct {
	Email       string
	Nickname    string
	FirstName   string
	LastName    string
	Password    string
	DateOfBirth string
	About       string
	ImageExists bool
}

type loginData struct {
	Email    string
	Password string
}

func getUserData(id int, userid int) database.DisplayUser {

	dbUser := database.GetUserById(id)

	user := database.DisplayUser{
		Id:          dbUser.Id,
		Nickname:    dbUser.Nickname,
		FirstName:   dbUser.FirstName,
		LastName:    dbUser.LastName,
		DateOfBirth: dbUser.DateOfBirth,
		About:       dbUser.About,
		Image:       dbUser.Image,
		Public:      dbUser.Public,
	}
	follows, _ := database.CheckFollow(userid, id)
	if dbUser.Public || follows {
		user.DateOfBirth = dbUser.DateOfBirth
		user.About = dbUser.About
	}

	return user
}

func registerUser(data registerData, fileHeader *multipart.FileHeader) (string, int) {
	msg := ""
	_, emailTaken := database.GetUserByEmail(data.Email)
	if emailTaken {
		msg = "Email already taken"
		return msg, -1
	}
	nameTaken := false
	if data.Nickname != "" {
		_, nameTaken = database.GetUserByNickname(data.Nickname)
	}
	if nameTaken {
		msg = "Nickname already taken"
		return msg, -1
	}

	if data.Password == "" || data.Email == "" || data.FirstName == "" || data.LastName == "" {
		msg = "Please fill out all fields"
		return msg, -1
	}
	re := regexp.MustCompile(`^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`) //   @ POSSIBLY REMOVABLE @
	if !re.MatchString(data.Email) {
		msg = "Invalid Email address"
		return msg, -1
	}
	imagePath := ""
	if data.ImageExists {
		imagePath = filepath.Ext(fileHeader.Filename)
	}
	createdAt := time.Now().UnixMilli()
	dateOfBirth, err := time.Parse("2006-01-02", data.DateOfBirth)
	user := database.User{Email: data.Email, Nickname: data.Nickname, FirstName: data.FirstName, LastName: data.LastName, DateOfBirth: dateOfBirth.UnixMilli(), About: data.About, ImagePath: imagePath, CreatedAt: createdAt}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), -1)
	if err != nil {
		fmt.Println(err)
		//errorHandler(w, http.StatusInternalServerError)
		return "InternalServerError", -1
	}
	user.Passwordhash = hash
	err, id := database.InsertUser(user)
	if err != nil {
		fmt.Println(err)
		//errorHandler(w, http.StatusInternalServerError)
		return "InternalServerError", -1
	}
	if data.ImageExists {
		file, err := fileHeader.Open()
		if err != nil {
			fmt.Println("pp popo")
			fmt.Println(err)
			return "Error opening file", -1
		}
		defer file.Close()

		fileBytes, err := ioutil.ReadAll(file)
		if err != nil {
			fmt.Println(err)
			fmt.Println("toto pepe")
			return "Error reading file", -1
		}
		filename := strconv.Itoa(id) + filepath.Ext(fileHeader.Filename)
		filePath := filepath.Join("..", "frontend", "images", "user", filename)

		err = ioutil.WriteFile(filePath, fileBytes, 0644)
		if err != nil {
			fmt.Println(err)
			fmt.Println("seveve")
			return "Error saving file", -1
		}
	}
	return "Account created", id
	//http.Redirect(w, r, "/", http.StatusSeeOther)
}

func loginUser(data loginData) (string, string) {

	user, _ := database.GetUserByEmail(data.Email)
	if data.Email != user.Email {
		return "No user with that email exists", ""
	}
	if bcrypt.CompareHashAndPassword(user.Passwordhash, []byte(data.Password)) != nil {
		return "Invalid password", ""
	}
	sessionString, err := securerandom.Base64InBytes(32)
	if err != nil {
		return "InternalServerError", ""
	}
	sessionHash, err := bcrypt.GenerateFromPassword([]byte(sessionString), -1)
	if err != nil {
		return "InternalServerError", ""
	}
	createdAt := time.Now().UnixMilli()
	session := database.Session{UserId: user.Id, SessionHash: sessionHash, CreatedAt: createdAt}
	id, err := database.InsertSession(session)
	if err != nil {
		fmt.Println(err)
	}

	return "Logged in, yay", strconv.Itoa(user.Id) + ":" + strconv.Itoa(id) + ":" + sessionString
}

func getUsers() string {
	posts, _ := database.GetAllUsers()
	blob, _ := json.Marshal(posts)
	return string(blob)
}
