package mongodb

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"job-status-service/internal/repository"
)

type collection[T any] struct {
	coll *mongo.Collection
}

func newCollection[T any](coll *mongo.Collection) *collection[T] {
	return &collection[T]{coll: coll}
}

func byID(id bson.ObjectID) bson.D {
	return bson.D{{
		Key:   "_id",
		Value: id,
	}}
}

// listSorted: o pagina din documentele care se potrivesc cu filter, plus numarul lor total.
func (c *collection[T]) listSorted(ctx context.Context, filter, sort bson.D, offset, limit int) ([]T, int, error) {
	total, err := c.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, convertError(err)
	}
	opts := options.Find().
		SetSort(sort).
		SetSkip(int64(offset)).
		SetLimit(int64(limit))
	docs, err := c.findAll(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}

	return docs, int(total), nil
}

func (c *collection[T]) Get(ctx context.Context, id bson.ObjectID) (T, error) {
	return c.findOne(ctx, byID(id))
}

func (c *collection[T]) GetMany(ctx context.Context, ids []bson.ObjectID) ([]T, error) {
	if len(ids) == 0 {
		return []T{}, nil
	}
	filter := bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}}
	return c.findAll(ctx, filter, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
}

func (c *collection[T]) findOne(ctx context.Context, filter bson.D) (T, error) {
	var doc T
	err := c.coll.FindOne(ctx, filter).Decode(&doc)
	return doc, convertError(err)
}

func (c *collection[T]) findAll(ctx context.Context, filter bson.D, opts *options.FindOptionsBuilder) ([]T, error) {
	cursor, err := c.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, convertError(err)
	}
	docs := []T{}
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, convertError(err)
	}
	return docs, nil
}

func convertError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, mongo.ErrNoDocuments):
		return repository.ErrNotFound
	case mongo.IsTimeout(err), mongo.IsNetworkError(err):
		return fmt.Errorf("%w: %v", repository.ErrUnavailable, err)
	}
	return err
}
