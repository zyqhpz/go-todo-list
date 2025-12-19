package config

type Config struct {
	FileName string
}

var AppConfig Config

func InitConfig() {
	AppConfig = Config{
		FileName: "data.json",
	}
}
