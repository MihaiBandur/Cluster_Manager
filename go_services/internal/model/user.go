package model

import "go.mongodb.org/mongo-driver/v2/bson"

// User este documentul din colectia users
type User struct {
	ID          bson.ObjectID `bson:"_id"`           // Id-ul uer-ului generat de catre mongodb
	IDUserGRPC  string        `bson:"id_user_grpc"`  // uid-ul contului din serviul gprc
	UserName    string        `bson:"userName"`      // copiat din serviciul grpc
	IDCompClust []ManagedRef  `bson:"id_comp_clust"` //lista de calculatoare si clustere afalte in subordinea maintaner-ului
}

type ManagedRef struct {
	ID  bson.ObjectID `bson:"id"`
	Tip string        `bson:"tip"`
}

// valorile pentru ce are in subordine un maintai
const (
	TipCalculator = "calculator"
	TipCluster    = "cluster"
)
