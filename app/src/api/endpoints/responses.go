package endpoints

import (
	"net/http"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/gin-gonic/gin"
)

func StatusOk(c *gin.Context, msg base.ErrorMessage) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": msg.String(),
	})
}

func StatusCreated(c *gin.Context, msg base.ErrorMessage) {
	c.JSON(http.StatusCreated, gin.H{
		"status":  "ok",
		"message": msg.String(),
	})
}

func BadRequest(c *gin.Context, err error, msg base.ErrorMessage) {
	c.JSON(http.StatusBadRequest, gin.H{
		"status":  "error",
		"error":   err.Error(),
		"message": msg.String(),
	})
}

func ServerError(c *gin.Context, err error, msg base.ErrorMessage) {
	c.JSON(http.StatusInternalServerError, gin.H{
		"status":  "error",
		"error":   err.Error(),
		"message": msg.String(),
	})
}

func ContentNotFound(c *gin.Context, err error, msg base.ErrorMessage) {
	c.JSON(http.StatusNoContent, gin.H{
		"status":  "ok",
		"message": msg.String(),
	})
}

func GenericResponse(c *gin.Context, msg string, body any) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": msg,
		"body":    body,
	})
}

func JobNotDone(c *gin.Context) {
	c.Status(http.StatusAccepted)
}
