package repository

import (
	config "WebService/Config"
	model "WebService/Model"
	util "WebService/Util"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AddProduct(c *gin.Context) {
	var product model.Product
	var exist bool
	if err := c.ShouldBindBodyWithJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if product.Price < 1 || product.Name == "" || product.Sku == "" {
		c.JSON(http.StatusOK, util.ResponseMessage(201, "Validation failed: Price must be at least 1, and Name/SKU cannot be empty", nil))
		return
	}
	query := "SELECT EXISTS(SELECT 1 FROM products where sku = $1)"
	err := config.Database.QueryRowContext(c, query, product.Sku).Scan(&exist)
	if exist {
		c.JSON(http.StatusOK, util.ResponseMessage(201, "Validation failed: SKU Already Exist", nil))
		return
	}
	query = "INSERT INTO products (sku,name,price,stock,is_active) VALUES ($1,$2,$3,$4,$5) RETURNING id"
	err = config.Database.QueryRowContext(c, query, product.Sku, product.Stock, product.Price, product.Stock,
		product.Is_active).Scan(&product.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, util.ResponseMessage(401, "Error Create Product ", err.Error()))
		return

	}
	c.JSON(http.StatusOK, util.ResponseMessage(200, "Product Successfuly Created", product))

}

func GetAllProduct(c *gin.Context) {
	var product []model.Product
	search := c.Query("search")
	limit := c.Query("limit")
	page := c.Query("page")
	query := "SELECT * from products"
	var args []interface{}
	if search != "" {
		query += " WHERE sku ILIKE $1 OR name ILIKE $1 and is_active = true"
		args = append(args, "%"+search+"%")
	} else {
		query += " WHERE is_active = true"
	}

	if limit != "" {
		if search != "" {
			query += " LIMIT $2"
			args = append(args, limit)
		} else {
			query += " LIMIT $1"
			args = append(args, limit)
		}
	}
	if page != "" {
		if search != "" {
			query += " OFFSET $3"
			args = append(args, page)
		} else {
			query += " OFFSET $2"
			args = append(args, page)
		}
	}

	rows, err := config.Database.QueryContext(c, query, args...)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product No Found", err.Error()))
		return
	}
	for rows.Next() {
		var p model.Product

		err := rows.Scan(
			&p.Id,
			&p.Sku,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.Is_active,
			&p.Created_at,
		)
		if err != nil {
			c.JSON(http.StatusOK, util.ResponseMessage(404, "Product Not Found", err.Error()))
			return
		}
		product = append(product, p)
	}

	c.JSON(http.StatusOK, util.ResponseMessage(200, "", product))

}

func GetProductByID(c *gin.Context) {
	var product model.Product
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	query := "SELECT id,sku,name,price,stock,is_active,created_at from products where id = $1"
	err := config.Database.QueryRowContext(c, query, id).Scan(&product.Id, &product.Sku, &product.Name, &product.Price, &product.Stock, &product.Is_active,
		&product.Created_at)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	c.JSON(http.StatusOK, util.ResponseMessage(200, "", product))

}

func DeleteProductByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	query := "SELECT * FROM products where id = $1"
	result, err := config.Database.ExecContext(c, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	row, err := result.RowsAffected()
	if err != nil || row == 0 {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}

	query = "SELECT * FROM stock_movements where product_id = $1 limit 1"
	result, err = config.Database.ExecContext(c, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	row, err = result.RowsAffected()
	log.Println(row)
	if err != nil || row > 0 {
		c.JSON(http.StatusConflict, util.ResponseMessage(409, "", gin.H{
			"error": gin.H{
				"code": "PRODUCT_HAS_HISTORY"}}))
		return
	}
	query = "DELETE FROM products where id = $1"
	res, err := config.Database.ExecContext(c, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", rowsAffected))
		return
	}
	c.JSON(http.StatusOK, util.ResponseMessage(200, "Product Success Delete", nil))

}

func UpdateProductStockByID(c *gin.Context) {
	var stock model.Stock
	var product model.Product
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	if err := c.ShouldBindBodyWithJSON(&stock); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if stock.Qty < 1 {
		c.JSON(http.StatusOK, util.ResponseMessage(201, "Validation failed: QTY must be at least 1", nil))
		return
	}
	query := "SELECT id,sku,name,price,stock,is_active,created_at from products where id = $1"
	err := config.Database.QueryRowContext(c, query, id).Scan(&product.Id, &product.Sku, &product.Name, &product.Price, &product.Stock, &product.Is_active,
		&product.Created_at)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	if stock.Type != "out" && stock.Type != "in" {
		c.JSON(http.StatusOK, util.ResponseMessage(404, "Type Not Found", nil))
		return
	}
	if stock.Type == "out" {
		//check stock
		if product.Stock < stock.Qty {
			c.JSON(http.StatusConflict, util.ResponseMessage(409, "", gin.H{
				"error": gin.H{
					"code":      "INSUFFICIENT_STOCK",
					"available": product.Stock}}))
			return
		}
		product.Stock -= stock.Qty
	} else {
		product.Stock += stock.Qty
	}
	query = "UPDATE products set stock = $1 where id = $2"
	result, err := config.Database.ExecContext(c, query, product.Stock, product.Id)
	if err != nil || result == nil {
		c.JSON(http.StatusConflict, util.ResponseMessage(409, "Error Update Product ", err.Error()))
		return
	}
	//add to movement table
	query = "INSERT INTO stock_movements (product_id,type,qty,note) VALUES ($1,$2,$3,$4)"
	row, err := config.Database.QueryContext(c, query, product.Id, stock.Type, stock.Qty, stock.Note)
	if err != nil || row == nil {
		c.JSON(http.StatusConflict, util.ResponseMessage(409, "Error Add Movement ", err.Error()))
		return

	}
	c.JSON(http.StatusOK, util.ResponseMessage(200, "Product Successfuly Change", product))
}

func GetProductMovement(c *gin.Context) {
	var stock model.Stock
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Product Not Found", nil))
		return
	}
	query := "SELECT id,type,qty,note,created_at from stock_movements where product_id = $1 order by created_at desc limit 1"
	err := config.Database.QueryRowContext(c, query, id).Scan(&stock.Id, &stock.Type, &stock.Qty, &stock.Note, &stock.Created_at)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Movement Not Found", nil))
		return
	}
	c.JSON(http.StatusOK, util.ResponseMessage(200, "Success", stock))
}
