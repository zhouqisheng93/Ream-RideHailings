package init

func init() {
	ViperInit()
	//NacosInit()
	MysqlInit()
	GrpcUserClient()
	RedisInt()
	EsInit()
}
