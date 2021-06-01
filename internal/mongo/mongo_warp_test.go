package mongo

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"soccer/message"

	"github.com/mongodb/mongo-go-driver/bson"
	"github.com/mongodb/mongo-go-driver/bson/primitive"
	"github.com/mongodb/mongo-go-driver/x/bsonx"
	"golang.org/x/net/context"
)

func TestMongo(t *testing.T) {
	redisConf := MongoConfig{Addr: "mongodb://192.168.40.196:27017", Name: Local_Mongo}
	err := MongoMgr.Add(redisConf)
	if err != nil {
		t.Errorf("The error is not nil, but it should be, err=%v", err)
	}

	collection := LocalMongo().Database("battle").Collection("record")
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

	res, errInsert := collection.InsertOne(ctx, bson.M{"name": "pi", "value": 3.14159})
	if errInsert != nil {
		t.Errorf("The error is not nil, but it should be, err=%v", errInsert)
	}

	id := res.InsertedID.(primitive.ObjectID)

	if s, err := strconv.ParseInt(id.Hex()[0:8], 16, 32); err == nil {
		fmt.Printf("%+v|%d|\n", id, s)
	}

	fmt.Println(id.String())
	fmt.Println(id.Hex())
	t.Logf("the insert expected greeting is %v.\n", id)

	// query
	var result struct {
		Name  string
		Value float64
	}
	//collection.FindOne(ctx, bson.M{"_id": id}).Decode(&result)
	//fmt.Println(result)
	objectId, err := GetObjectId([]byte(id.Hex()))
	if err != nil {
		t.Errorf("The error is not nil, but it should be, err=%v", err)
	}

	collection.FindOne(ctx, bson.M{"_id": objectId}).Decode(&result)
	fmt.Println(result)

}

func TestMongo2(t *testing.T) {
	redisConf := MongoConfig{Addr: "mongodb://192.168.40.196:27017", Name: Local_Mongo}
	err := MongoMgr.Add(redisConf)
	if err != nil {
		t.Errorf("The error is not nil, but it should be, err=%v", err)
	}

	// 构建存储数据
	record := &message.BattleRecord{Mode: int32(7)}
	recordPlayer := &message.BattleRecord_Player{
		RoleId: 888,
		Name:   "232324",
		Score:  12300,
		Result: 1,
		Data:   []int32{1, 2, 3, 4, 5},
		IsMvp:  true,
		Camp:   1,
		Occ:    9,
	}
	record.Players = append(record.Players, recordPlayer)

	collectionName := GetCollectionOnDay(time.Now())
	collection := LocalMongo().Database("battle").Collection(collectionName)

	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
	res, errInsert := collection.InsertOne(ctx, record)
	if errInsert != nil {
		fmt.Errorf("The error is not nil, but it should be, err=%v", errInsert)
	}

	id := res.InsertedID.(primitive.ObjectID)

	result := &message.BattleRecord{}
	ret := collection.FindOne(ctx, bson.M{"_id": id})
	ret.Decode(result)
	fmt.Println(result)
}

func TestMongo3(t *testing.T) {
	redisConf := MongoConfig{Addr: "mongodb://192.168.40.196:27017", Name: Local_Mongo}
	err := MongoMgr.Add(redisConf)
	if err != nil {
		t.Errorf("The error is not nil, but it should be, err=%v", err)
	}

	db := LocalMongo().Database("test")
	err = db.RunCommand(
		context.Background(),
		bsonx.Doc{
			{"create", bsonx.String("collection")},
			{"capped", bsonx.Boolean(true)},
			{"size", bsonx.Int32(64 * 1024)},
			{"max", bsonx.Int32(1)},
		},
	).Err()

	if err != nil {
		//	t.Errorf("The error is not nil, but it should be, err=%v", err)
	}
	coll := db.Collection("collection")
	ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

	_, errInsert := coll.InsertOne(ctx, bson.M{"name": "pi", "value": 6666})
	if errInsert != nil {
		t.Errorf("The error is not nil, but it should be, err=%v", errInsert)
	}

}
