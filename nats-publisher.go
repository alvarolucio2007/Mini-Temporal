package main

import (
	"encoding/json/v2"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type message struct {
	Message string `json:"message"`
	Time    int    `json:"time"`
}

func main() {
	// Connect to NATS demo server
	nc, err := nats.Connect("0.0.0.0:4222")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	// Publish a message
	message := message{"nah bro", time.Now().Second()}
	jsonMessage, err := json.Marshal(message)
	if err != nil {
		log.Fatal(err)
	}
	err = nc.Publish("hello", jsonMessage)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Message published to hello")
}
