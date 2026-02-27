package main

import (
	"fmt"
	"tempsoc/database"
	"time"
)

type createEventData struct {
	GroupId     int
	Title       string
	Description string
	EventTime   string
}

type eventParticipantsData struct {
	Going    []database.ShortDisplayUser
	NotGoing []database.ShortDisplayUser
}

type participateData struct {
	EventId int
	Going   bool
}

func createEvent(userid int, data createEventData) {
	inGroup, _ := database.CheckGroupMember(data.GroupId, userid)
	if !inGroup {
		return
	}
	fmt.Println(data.EventTime)
	time, err := time.Parse("2006-01-02T15:04 ", data.EventTime)
	fmt.Println(time)
	if err != nil {
		fmt.Println(err)
	}
	event := database.Event{
		GroupId:     data.GroupId,
		CreatorId:   userid,
		Title:       data.Title,
		Description: data.Description,
		EventTime:   time.UnixMilli(),
	}
	err = database.InsertEvent(event)
	if err != nil {
		fmt.Println(err)
	}
}

func participateEvent(userid int, data participateData) {
	event, err := database.GetGroupEvent(userid, data.EventId)
	if err != nil {
		fmt.Println(err)
	}
	if (event == database.DisplayEvent{}) {
		fmt.Println("not workers")
		return
	}
	_, exists, _ := database.GetEventParticipantStatus(userid, data.EventId)
	if !exists {
		database.InsertEventParticipant(database.EventParticipant{
			EventId: data.EventId,
			UserId:  userid,
			Going:   data.Going,
		})
	} else {
		fmt.Println("exists")
		database.UpdateEventParticipant(data.EventId, userid, data.Going)
	}

}
