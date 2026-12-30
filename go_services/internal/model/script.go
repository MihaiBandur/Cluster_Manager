package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Script struct {
	ID        bson.ObjectID `bson:"_id"`
	Name      string        `bson:"name"`
	StorePath string        `bson:"store_path"` //calea locata fata de servociul de gestiune
	StoreComp string        `bson:"store_comp"` //calea locala pe calculatorul gazda
	IsActive  bool          `bson:"is_active"`  // daca scriptul este activ sa nu
}
