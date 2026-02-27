package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tempsoc/database"
)

func createEventHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	data := createEventData{}
	err = json.Unmarshal(respBytes, &data)
	if err != nil {
		fmt.Println(err)
	}
	createEvent(userid, data)
	fmt.Fprint(w, "")
}

func getGroupEventsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data, _ := database.GetGroupEvents(userid, id)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func getEventsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	data, _ := database.GetAllEvents(userid)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func getEventHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	data, _ := database.GetGroupEvent(userid, id)

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func getEventParticipantsHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	goers, stayers, _ := database.GetEventParticipants(userid, id)
	data := eventParticipantsData{
		Going:    goers,
		NotGoing: stayers,
	}
	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func getEventParticipantStatusHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	id := -1
	err = json.Unmarshal(respBytes, &id)
	going, exists, _ := database.GetEventParticipantStatus(userid, id)
	data := 0
	if exists && !going {
		data = 1
	} else if exists && going {
		data = 2
	}

	blob, _ := json.Marshal(data)
	fmt.Fprintf(w, string(blob))
}

func participateEventHandler(w http.ResponseWriter, r *http.Request) {
	_, userid := checkSession(r)
	respBytes, err := io.ReadAll(r.Body)
	if err != nil {
		panic(err)
	}

	data := participateData{}
	err = json.Unmarshal(respBytes, &data)

	participateEvent(userid, data)
	fmt.Fprint(w, "")
}
