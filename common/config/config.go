package config

type Mysql struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}
type Redis struct {
	Host     string
	Port     int
	Password string
	Database int
}
type Zhi struct {
	APPID      string
	PrivateKey string
	NotifyUrl  string
	ReturnUrl  string
}
type Sms struct {
	ApiID  string
	ApiKEY string
}
type Es struct {
	Host string
}
type QiNiuYun struct {
	AccessKey string
	SecretKey string
	Bucket    string
	Url       string
}

type BaiDuFace struct {
	AppId     string
	ApiKey    string
	SecretKey string
	BaseUrl   string
	GroupId   string
	Score     int
}

type RealName struct {
	AppCode string
	AppKey  string
	AppSec  string
	BaseURL string
}

type Coze struct {
	ApiKey string // 个人访问令牌 (Personal Access Token)
	BotId  string // 机器人ID
	BaseUrl string // API域名 (默认 https://api.coze.cn)
}

type Config struct {
	Mysql
	Redis
	Zhi
	Sms
	Es
	QiNiuYun
	BaiDuFace
	RealName
	Coze
}
