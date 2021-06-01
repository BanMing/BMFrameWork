package mongo

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"soccer/internal/config"
	"soccer/internal/core"
	"soccer/internal/core/routine"

	"github.com/mongodb/mongo-go-driver/bson/primitive"
	"github.com/mongodb/mongo-go-driver/mongo"
	"golang.org/x/net/context"
)

const (
	Local_Mongo = "LocalMongo"
)

func InitDefaultConfig() {
	redisConf := MongoConfig{Addr: config.Content.String("mongo_addr"), Name: Local_Mongo}
	MongoMgr.Add(redisConf)
}

func LocalMongo() *Mongo {
	return MongoMgr.GetMongo(Local_Mongo)
}

func GetObjectId(data []byte) (primitive.ObjectID, error) {
	IDByte := [12]byte{}
	if len(data) != 24 {
		return primitive.ObjectID(IDByte), fmt.Errorf("GetObjectId data len is actual is %d, is not expected 24", len(data))
	}

	hexArr := make([]byte, 12)
	hex.Decode(hexArr, data)

	copy(IDByte[:], hexArr)
	return primitive.ObjectID(IDByte), nil
}

func GetUnixTime(data []byte) (time.Time, error) {
	if len(data) < 8 {
		return time.Unix(0, 0), fmt.Errorf("GetUnixTime data len is actual is %d, is not expected 8", len(data))
	}

	val, err := strconv.ParseInt(string(data[0:8]), 16, 32)
	if err != nil {
		return time.Unix(0, 0), fmt.Errorf("GetUnixTime ParseInt Error=%s", err)
	}

	return time.Unix(val, 0), nil
}

// 每天生成不同的collection
func GetCollectionOnDay(now time.Time) string {
	return core.Sprintf("%d-%d-%d",
		now.Year(), now.Month(), now.Day())
}

// 获取collection name
func GetCollectionName(data []byte) (string, error) {
	time, err := GetUnixTime(data)
	if err != nil {
		return "", err
	}
	name := GetCollectionOnDay(time)
	return name, nil
}

//func BattleInsert(collection string, document interface{}, opts ...*options.InsertOneOptions) {
//	c := LocalMongo().Database("battle").Collection(collection)
//	insertOne(c, document)
//}

func InsertOne(c *mongo.Collection, document interface{}) {
	routine.Go(func() {
		ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
		if _, error := c.InsertOne(ctx, document); error != nil {
			logger.Errorf("BattleInsert error, collection=%s, document=%v, InsertOne error=%s", c.Name(), document, error)
		}
	})
}

func InsertMany(c *mongo.Collection, documents []interface{}) {
	routine.Go(func() {
		ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
		if _, error := c.InsertMany(ctx, documents); error != nil {
			logger.Errorf("BattleInsert error, collection=%s, document=%v, InsertMany error=%s", c.Name(), documents, error)
		}
	})
}
