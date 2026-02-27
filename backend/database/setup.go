package database

import (
	"database/sql"

	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/sqlite3"
	_ "github.com/golang-migrate/migrate/source/file"
	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	Id           int
	Nickname     string
	Email        string
	Passwordhash []byte
	FirstName    string
	LastName     string
	DateOfBirth  int64
	Image        string
	About        string
	Public       bool
	CreatedAt    int64
	ImagePath    string
}

type Session struct {
	Id          int
	UserId      int
	SessionHash []byte
	CreatedAt   int64
}

type Post struct {
	Title      string
	Body       string
	UserId     int
	GroupId    int
	Visibility int
	ImagePath  string
	CreatedAt  int64
}

type Comment struct {
	Id        int
	Body      string
	UserId    int
	PostId    int
	CreatedAt int64
	ImagePath string
}

type DisplayPost struct {
	Id            int
	Title         string
	Body          string
	UserId        int
	GroupId       int
	GroupName     string
	CreatedAt     int64
	UserNickname  string
	UserFirstName string
	UserLastName  string
	UserImage     string
	ImageExists   bool
}

type DisplayComment struct {
	Id            int
	Body          string
	UserId        int
	PostId        int
	CreatedAt     int64
	UserNickname  string
	UserFirstName string
	UserLastName  string
	UserImage     string
	ImagePath     string
}

type DisplayUser struct {
	Id          int
	Nickname    string
	FirstName   string
	LastName    string
	DateOfBirth int64
	About       string
	Image       string
	Public      bool
	ImagePath   string
}

type ShortDisplayUser struct {
	Id        int
	Nickname  string
	FirstName string
	LastName  string
	Image     string
	Public    bool
}

type Group struct {
	Id          int
	CreatorId   int
	Title       string
	Description string
}

type DisplayGroup struct {
	Id          int
	CreatorId   int
	Title       string
	Description string
	Status      int
}

type GroupMember struct {
	Id      int
	GroupId int
	UserId  int
}

type GroupInvite struct {
	Id      int
	GroupId int
	UserId  int
	Request bool
}

type PostViewer struct {
	Id     int
	PostId int
	UserId int
}

type Event struct {
	Id          int
	GroupId     int
	CreatorId   int
	Title       string
	Description string
	EventTime   int64
}

type DisplayEvent struct {
	Id               int
	GroupId          int
	GroupName        string
	CreatorId        int
	CreatorNickname  string
	CreatorFirstName string
	CreatorLastName  string
	CreatorImage     string
	Title            string
	Description      string
	EventTime        int64
	Going            int
	NotGoing         int
	Status           int
}

type EventParticipant struct {
	Id      int
	EventId int
	UserId  int
	Going   bool
}

type PrivateMessage struct {
	Id         int
	SenderId   int
	ReceiverId int
	Message    string
}

type GroupMessage struct {
	Id       int
	SenderId int
	GroupId  int
	Message  string
}

const file string = "database/forum.db"

var database *sql.DB

func Initialize() {
	db, err := sql.Open("sqlite3", file)

	if err != nil {
		panic(err)
	}

	//if _, err := db.Exec(create); err != nil {
	if err := Migrate(db); err != nil {
		panic(err)
	}

	database = db
}

func Migrate(db *sql.DB) error {

	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithDatabaseInstance("file://database/migrations/sqlite", "sqlite3", driver)
	if err != nil {
		return err
	}
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}
