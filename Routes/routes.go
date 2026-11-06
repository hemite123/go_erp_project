package routes

import (
	repository "WebService/Repository"

	"github.com/gin-gonic/gin"
)

func PostCollection(r *gin.Engine) {
	r.POST("/api/product", repository.AddProduct)
	r.POST("/api/product/:id/stock", repository.UpdateProductStockByID)
	r.POST("/api/orders", repository.AddOrder)
	r.POST("/api/orders/:id/cancel", repository.CancelOrder)
}

func GetCollection(r *gin.Engine) {
	r.GET("/api/product", repository.GetAllProduct)
	r.GET("/api/product/:id/movements", repository.GetProductMovement)
	r.GET("/api/orders/:id", repository.GetOrderByID)
}

func OptionCollection(r *gin.Engine) {
	r.PUT("/api/product/:id", repository.GetProductByID)
}

func DeleteCollection(r *gin.Engine) {
	r.DELETE("/api/product/:id", repository.DeleteProductByID)
}

// Dont Change This
func Loader(r *gin.Engine) {
	PostCollection(r)
	GetCollection(r)
	OptionCollection(r)
	DeleteCollection(r)
}
