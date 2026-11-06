package main

import (
	config "WebService/Config"
	routes "WebService/Routes"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	config.DBLoader(".env")
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	routes.Loader(r)
	r.Run()
	//END Listerner TCP
}
