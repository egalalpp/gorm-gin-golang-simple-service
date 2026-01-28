package http

import (
	"GIN/models"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func GenerateUUID() string {
	return uuid.NewString()
}

type TaskServer struct {
	store  *models.DBStorage
	logger *zap.SugaredLogger
}

func NewTaskServer(logger *zap.SugaredLogger, store *models.DBStorage) *TaskServer {
	return &TaskServer{
		store:  store,
		logger: logger,
	}
}

func (s *TaskServer) CreateTask(c *gin.Context) {
	var res models.Data
	if err := c.ShouldBindJSON(&res); err != nil {
		s.logger.Warnw("failed to bind json data", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "field 'value' is required!",
		})
		return
	}
	id := GenerateUUID()

	if err := s.store.Add(id, &res); err != nil {
		s.logger.Errorw("failed to add data in storage", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "server error",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "created",
		"uuid":   id,
	})

}

func (s *TaskServer) GetTask(c *gin.Context) {
	uuid := c.Param("id")
	output, err := s.store.GetById(uuid)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			s.logger.Errorw("error", err)
			c.JSON(http.StatusNotFound, gin.H{
				"status": "not found",
			})
			return
		} else {
			s.logger.Warnw("failed to get item by id", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "get",
		"task":   output,
	})
}

func (s *TaskServer) GetAllTasks(c *gin.Context) {
	res := s.store.GetAll()
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"res":    res,
	})
}

func (s *TaskServer) DeleteTask(c *gin.Context) {
	uuid := c.Param("id")
	err := s.store.Delete(uuid)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			s.logger.Errorw("error", err)
			c.JSON(http.StatusNotFound, gin.H{
				"status": "not found",
			})
			return
		} else {
			s.logger.Errorw("server error", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"status": "internal server error",
			})
			return
		}
	}

	c.JSON(http.StatusNoContent, nil)
}
