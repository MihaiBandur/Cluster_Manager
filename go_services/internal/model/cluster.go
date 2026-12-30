package model

import "go.mongodb.org/mongo-driver/v2/bson"

// Cluster este documentul din colectia "clusters"
type Cluster struct {
	ID      bson.ObjectID   `bson:"_id"`
	Nume    string          `bson:"nume"`
	IDComp  []bson.ObjectID `bson:"id_comp"`  // calculatoarele din cluster
	IDUsers []bson.ObjectID `bson:"id_users"` // maintainerii pe un cluster
}
