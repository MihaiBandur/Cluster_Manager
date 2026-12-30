package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"job-status-service/internal/model"
	"job-status-service/internal/repository"
)

const (
	usersCollection = "users"
	tasksCollection = "tasks"
)

func CollectionNames() []string {
	return []string{usersCollection, tasksCollection}
}

type userRepository struct {
	*collection[model.User]
}

func NewUserRepository(db *mongo.Database) repository.UserRepository {
	return &userRepository{newCollection[model.User](db.Collection(usersCollection))}
}

func (r *userRepository) FindByGRPCID(ctx context.Context, uid string) (model.User, error) {
	return r.findOne(ctx, bson.D{{Key: "id_user_grpc", Value: uid}})
}

// ---------- task-uri ----------

type taskRepository struct {
	*collection[model.Task]
}

func NewTaskRepository(db *mongo.Database) repository.TaskRepository {
	return &taskRepository{newCollection[model.Task](db.Collection(tasksCollection))}
}

var notNotified = bson.E{Key: "notification", Value: bson.D{{Key: "$ne", Value: true}}}

func (r *taskRepository) Unnotified(ctx context.Context, limit int) ([]model.Task, error) {
	opts := options.Find().SetSort(bson.D{
		{Key: "date", Value: 1},
		{Key: "_id", Value: 1},
	}).SetLimit(int64(limit))
	return r.findAll(ctx, bson.D{
		notNotified}, opts)
}

func (r *taskRepository) MarkNotified(ctx context.Context, id bson.ObjectID, state string) (bool, error) {
	if state == "" {
		state = model.TaskPending
	}

	filter := append(byID(id), taskFilter(repository.TaskFilter{State: state})...)
	update := bson.D{{
		Key: "$set", Value: bson.D{{Key: "notification", Value: true}},
	}}

	result, err := r.coll.UpdateOne(ctx, filter, update)
	if err != nil {
		return false, convertError(err)
	}
	return result.MatchedCount == 1, nil
}

func (r *taskRepository) Find(ctx context.Context, f repository.TaskFilter, offset, limit int) ([]model.Task, int, error) {
	return r.listSorted(ctx, taskFilter(f), bson.D{{Key: "_id", Value: -1}}, offset, limit)
}

func taskFilter(f repository.TaskFilter) bson.D {
	filter := bson.D{}
	if f.UserID != nil {
		filter = append(filter, bson.E{Key: "id_user", Value: *f.UserID})
	}
	switch f.State {
	case "":
	case model.TaskPending:
		// SP, Tabelul 6: un task fara state este pending. $in cu nil prinde si campul lipsa,
		// exact ca filtrul executorului din student-kit.
		filter = append(filter, bson.E{Key: "state", Value: bson.D{{Key: "$in", Value: bson.A{nil, model.TaskPending}}}})
	default:
		filter = append(filter, bson.E{Key: "state", Value: f.State})
	}
	if f.Status != "" {
		filter = append(filter, bson.E{Key: "status", Value: f.Status})
	}
	if f.TargetTip != "" {
		filter = append(filter, bson.E{Key: "target.tip", Value: f.TargetTip})
	}
	return filter
}
