package main

import (
	"GIN/http"
	"GIN/models"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/ilyakaznacheev/cleanenv"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Config struct {
	ConnString string `env:"CONN_STRING"`
}

func main() {

	var cfg Config
	if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
		panic(err)
	}

	db, err := gorm.Open(postgres.Open(cfg.ConnString), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	fmt.Println("Связь с базой установлена")

	logger, _ := zap.NewDevelopment()
	logger.Sync()
	sugar := logger.Sugar()

	storage := models.NewDBStorage(db)

	TaskServer := http.NewTaskServer(sugar, storage)

	r := gin.Default()

	r.POST("/tasks", TaskServer.CreateTask)
	r.GET("/tasks", TaskServer.GetAllTasks)
	r.GET("/tasks/:id", TaskServer.GetTask)
	r.DELETE("/tasks/:id", TaskServer.DeleteTask)

	r.Run(":8080")
}
