package util

import (
	"crypto/md5"
	"encoding/hex"
	"math/big"
	"math/rand"
	"strings"
	"time"

	uuid "github.com/satori/go.uuid"
	"gopkg.in/mgo.v2/bson"
)

/*
* 根据当前时间 生成的objectid
 */

func GenObjectId() string {
	return bson.NewObjectId().Hex()
}

/*
*根据objectid获取对应的时间戳
 */

func GetTimeWithObjectId(objectId string) int64 {
	return bson.ObjectIdHex(objectId).Time().UnixMilli()
}

/*
* 根据时间戳 生成对应的objectid
 */

func GenObjectIdWithTime(timestamp int64) string {
	t := time.Unix(0, timestamp*int64(time.Millisecond))
	return bson.NewObjectIdWithTime(t).Hex()
}

/*
* 生成uuid
 */

func GenUUID() string {
	return uuid.NewV4().String()
}

func GenUUIDWithoutHyphen() string {
	return strings.Replace(GenUUID(), "-", "", -1)
}

func GenRandomHashId() string {
	str := GenUUIDWithoutHyphen()
	// 创建一个 MD5 的哈希对象
	hash := md5.New()

	// 将字符串转换为字节数组并计算哈希值
	hash.Write([]byte(str))
	hashValue := hash.Sum(nil)

	// 将哈希值转换为十六进制字符串
	md5String := hex.EncodeToString(hashValue)
	return md5String
}

func GenerateRandomBase58(prefix string, length int) (string, error) {
	base58Chars := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	// 1. 生成随机字节
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	// 2. 转换为 Base58
	var result []byte
	num := new(big.Int).SetBytes(randomBytes)
	base := big.NewInt(58)
	zero := big.NewInt(0)

	for num.Cmp(zero) > 0 {
		mod := new(big.Int)
		num.DivMod(num, base, mod) // num / 58, 余数 mod
		result = append(result, base58Chars[mod.Int64()])
	}

	// 反转结果（因为计算时是倒序的）
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return prefix + string(result), nil
}
