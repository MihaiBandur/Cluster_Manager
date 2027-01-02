package model

import "go.mongodb.org/mongo-driver/v2/bson"

const (
	TipCalculator = "calculator"
	TipCluster    = "cluster"
)

// fisier identic cu cel din /go_services/internal/model/user.go
type User struct {
	ID          bson.ObjectID `bson:"_id"`
	IDUserGRPC  string        `bson:"id_user_grpc"`
	UserName    string        `bson:"userName"`
	IDCompClust []ManagedRef  `bson:"id_comp_clust"`
}

type ManagedRef struct {
	ID  bson.ObjectID `bson:"id"`
	Tip string        `bson:"tip"`
}
