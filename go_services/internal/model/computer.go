package model

import "go.mongodb.org/mongo-driver/v2/bson"

// Computer este documentul din colectia computers
type Computer struct {
	ID       bson.ObjectID   `bson:"_id"`
	IP       string          `bson:"IP"`
	Hostname string          `bson:"hostname,omitempty"`
	IDScript []bson.ObjectID `bson:"id_script"` // scripturile pe un calculator
	IDUsers  []bson.ObjectID `bson:"id_users"`  // maintainerii pe un calculator
}
