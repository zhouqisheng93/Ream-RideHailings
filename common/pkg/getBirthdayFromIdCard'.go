package pkg

import (
	"errors"
	"fmt"
)

// 从18位身份证号提取出生日期（格式：2006-01-02）
func GetBirthdayFromIdCard(idCard string) (string, error) {
	if len(idCard) != 18 {
		return "", errors.New("身份证号长度错误")
	}
	year := idCard[6:10]
	month := idCard[10:12]
	day := idCard[12:14]
	return fmt.Sprintf("%s-%s-%s", year, month, day), nil
}
