package pkg

import (
	"crypto/md5"
	"fmt"
)

func Md5(str string) string {

	//方法一
	data := []byte(str)
	has := md5.Sum(data)
	md5str1 := fmt.Sprintf("%x", has) //将[]byte转成16进制

	fmt.Println(md5str1)
	return md5str1

}
