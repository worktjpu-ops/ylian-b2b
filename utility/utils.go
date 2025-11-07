/**
 * Jwt工具类
 * @author Xinze
 * @since 2021/1/12
 * @File : jwt
 */
package utility

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"math"
	"math/rand"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/text/gstr"
)

// GetPlantformUid 获取平台用户Id
func GetPlantformUid(serviceUserId string, userId string) int {
	puid := fmt.Sprintf("%s-%s", serviceUserId, userId)
	return BkdrHash(puid)
}

// BkdrHash 计算BKDR哈希值
func BkdrHash(str string) int {
	seed := 131
	var hash int

	for _, char := range str {
		hash = seed*hash + int(char)
	}

	return hash & 0x7FFFFFFF
}

// 生成4位随机数字字符串
func GenerateRandomNumbers(n int) string {
	rand.Seed(time.Now().UnixNano())
	min := int64(1 * int(math.Pow10(n-1))) // 1000 for 4 digits
	max := int64(1*int(math.Pow10(n)) - 1) // 9999 for 4 digits
	return strconv.FormatInt(rand.Int63n(max-min+1)+min, 10)
}

func AnyToPgArray(a interface{}) any {
	if a == nil {
		return nil
	}

	return fmt.Sprintf("{%s}", gstr.JoinAny(a, ","))
}

func IsDemo(ctx context.Context) bool {
	return g.Cfg().MustGetWithEnv(ctx, "ENVIRONMENT").String() == "demo"
}
