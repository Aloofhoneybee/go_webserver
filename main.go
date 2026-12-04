package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Guest is a struct that tells teh kind of data i want
type Guest struct {
	name     string
	timeRung time.Time
}

// Gueststore just a place to store data so i can use the mutex on it to prevent mutiple writes
type Gueststore struct {
	Guests []Guest
	Mu     sync.Mutex
}

var Guests Gueststore

func main() {
	http.HandleFunc("POST /ring", ringing)
	http.HandleFunc("GET /ring", info)
	http.HandleFunc("GET /guests", getGuests)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("%v error starting server ", err)
	}
}

// info tells us what this webserver does when you send a get request to /ring
func info(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "This is a bell server send a post request to ring the bell \n")
}

// ringing just rings the bell and updates the inmemory guest list
func ringing(w http.ResponseWriter, req *http.Request) {
	Guests.Mu.Lock()

	defer Guests.Mu.Unlock()

	guest := Guest{
		name:     req.UserAgent(),
		timeRung: time.Now(),
	}
	Guests.Guests = append(Guests.Guests, guest)

	fmt.Fprintf(w, "The bell has been rung!\n Hi %v You rang at %v ", guest.name, guest.timeRung)
	fmt.Fprintf(w, "Check who else rang at http://localhost:8080/guests")
}

func getGuests(w http.ResponseWriter, req *http.Request) {
	for i, e := range Guests.Guests {
		fmt.Fprintf(w, "%v. who: %v , when :%v \n", i, e.name, e.timeRung)
	}
}
