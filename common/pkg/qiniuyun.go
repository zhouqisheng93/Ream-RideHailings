package pkg

//import (
//	"context"
//	"github.com/aws/aws-sdk-go/aws/credentials"
//	"github.com/qiniu/go-sdk/v7/storagev2/credentials"
//	"github.com/qiniu/go-sdk/v7/storagev2/http_client"
//	"github.com/qiniu/go-sdk/v7/storagev2/uploader"
//	"mime/multipart"
//	"taxi25k/common/config"
//)
//
//func Qiniuyun(file *multipart.FileHeader, s1 string) {
//	r1 := config.ConfigData.QiNiuYun
//	accessKey := r1.AccessKey
//	secretKey := config.ConfigData.QiNiuYun.SecretKey
//	mac := credentials.NewCredentials(accessKey, secretKey)
//	bucket := "if-pbl"
//	key := "github-x.png"
//	uploadManager := uploader.NewUploadManager(&uploader.UploadManagerOptions{
//		Options: http_client.Options{
//			Credentials: mac,
//		},
//	})
//	err := uploadManager.UploadReader(context.Background(), reader, &uploader.ObjectOptions{
//		BucketName: bucket,
//		ObjectName: &key,
//		CustomVars: map[string]string{
//			"name": "github logo",
//		},
//		FileName: "",
//	}, nil)
//	if err != nil {
//		return err
//	}
//}
