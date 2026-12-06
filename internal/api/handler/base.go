package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func responseValidateError(c *gin.Context, err error) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{
		"message": err.Error(),
		"data":    nil,
	})
}

func responseInternalServerError(c *gin.Context, err error) {
	logger := log.Default()
	logger.Print(err.Error())
	c.JSON(http.StatusInternalServerError, gin.H{
		"message": "Server error, please try again later.",
		"data":    nil,
	})
}
