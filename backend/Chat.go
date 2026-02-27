package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"tempsoc/database"

	"github.com/gorilla/websocket"
)

type chatter struct {
	UserId int
	Conn   *websocket.Conn
}

type sendMessageData struct {
	ToGroup    bool
	ReceiverId int
	Message    string
}

type newMessageData struct {
	ToGroup    bool
	SenderId   int
	ReceiverId int
	Message    string
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

var chatters []chatter

func chatHandler(w http.ResponseWriter, r *http.Request) {
	logged, userid := checkSession(r)
	if !logged {
		fmt.Fprint(w, "Ay! You not logged in >:(")
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	chatter := chatter{
		UserId: userid,
		Conn:   conn,
	}
	chatters = append(chatters, chatter)

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			for i, c := range chatters {
				if c == chatter {
					chatters = append(chatters[:i], chatters[i+1:]...)
				}
			}
			break
		}
		recieveMessage(chatter, message)

		//err = conn.WriteMessage(messageType, message)
	}
}

func recieveMessage(chatter chatter, message []byte) {
	data := sendMessageData{}
	err := json.Unmarshal(message, &data)
	if err != nil {
		fmt.Println(err)
		return
	}
	if !data.ToGroup {

		following, _ := database.CheckFollow(chatter.UserId, data.ReceiverId)
		followed, _ := database.CheckFollow(data.ReceiverId, chatter.UserId)
		if !followed && !following {
			return
		}
		newMessage := database.PrivateMessage{
			SenderId:   chatter.UserId,
			ReceiverId: data.ReceiverId,
			Message:    data.Message,
		}
		err := database.InsertPrivateMessage(newMessage)
		if err != nil {
			fmt.Println(err)
		}
		sendData, _ := json.Marshal(newMessage)
		for _, c := range chatters {
			if c == chatter || c.UserId == data.ReceiverId {
				c.Conn.WriteMessage(websocket.TextMessage, sendData)
			}
		}
	} else {
		inGroup, _ := database.CheckGroupMember(data.ReceiverId, chatter.UserId)
		if !inGroup {
			return
		}
		newMessage := database.GroupMessage{
			SenderId: chatter.UserId,
			GroupId:  data.ReceiverId,
			Message:  data.Message,
		}
		err := database.InsertGroupMessage(newMessage)
		if err != nil {
			fmt.Println(err)
		}
		sendData, _ := json.Marshal(newMessage)
		for _, c := range chatters {
			inGroup, _ := database.CheckGroupMember(data.ReceiverId, c.UserId)
			if inGroup {
				c.Conn.WriteMessage(websocket.TextMessage, sendData)
			}
		}
	}
}

func getPrivateMessagesHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	messages, _ := database.GetUserMessages(userid, id)
	data, _ := json.Marshal(messages)
	fmt.Fprint(w, string(data))
}

func getGroupMessagesHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	messages, _ := database.GetGroupMessages(userid, id)
	data, _ := json.Marshal(messages)
	fmt.Fprint(w, string(data))
}
