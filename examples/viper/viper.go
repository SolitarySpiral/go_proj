package viper

type Config struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

// func viper() {
// 	viper.SetConfigName("config") // имя файла без расширения
// 	viper.SetConfigType("yaml")   // или json
// 	viper.AddConfigPath(".")      // путь к папке с конфигом

// 	viper.AutomaticEnv()           // читает переменные окружения
// 	viper.SetDefault("port", 8080) // значения по умолчанию
// 	viper.SetDefault("mode", "dev")

// 	// Если файл есть — читаем, если нет — игнорируем
// 	if err := viper.ReadInConfig(); err != nil {
// 		log.Println("Файл конфига не найден, используем env и defaults")
// 	}

// 	var config Config
// 	if err := viper.Unmarshal(&config); err != nil {
// 		log.Fatal(err)
// 	}

// 	log.Printf("Конфиг загружен: %+v", config)
// }
