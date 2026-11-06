package repository

import (
	config "WebService/Config"
	model "WebService/Model"
	util "WebService/Util"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func AddOrder(c *gin.Context) {
	var order model.SalesOrder
	sku := make(map[string]int)
	skuUnitPrice := make(map[string]int)
	productID := make(map[string]int)
	var skus []string
	tx, err := config.Database.BeginTx(c, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()
	if err := c.ShouldBindBodyWithJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for _, item := range order.Items {
		if _, exists := sku[item.SKU]; !exists {
			skus = append(skus, item.SKU)
		}
		sku[item.SKU] += item.Qty
	}
	query := "select id,name,sku,stock,price from products where sku = ANY($1) FOR UPDATE"
	row, err := tx.QueryContext(c, query, pq.Array(skus))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	for row.Next() {
		var p model.Product
		if err := row.Scan(&p.Id, &p.Name, &p.Sku, &p.Stock, &p.Price); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if p.Stock < sku[p.Sku] {
			c.JSON(http.StatusConflict, util.ResponseMessage(409, "Item Name "+p.Name+" Out Of Stock", nil))
			return
		}
		order.Total += sku[p.Sku] * p.Price
		skuUnitPrice[p.Sku] = p.Price
		productID[p.Sku] = p.Id
	}
	err = tx.QueryRowContext(c, `INSERT INTO sales_orders (customer, total) VALUES ($1, $2) RETURNING id`, order.Customer, order.Total).Scan(&order.ID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	for _, item := range order.Items {
		_, err = tx.ExecContext(c,
			`INSERT INTO sales_order_items (order_id, sku, qty, unit_price) VALUES ($1, $2, $3, $4)`,
			order.ID, item.SKU, item.Qty, skuUnitPrice[item.SKU],
		)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}

		_, err = tx.ExecContext(c,
			`UPDATE products SET stock = stock - $1 WHERE sku = $2 and stock >= $1`,
			item.Qty, item.SKU,
		)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}

		query = "INSERT INTO stock_movements (product_id,type,qty,note) VALUES ($1,$2,$3,$4)"
		row, err := tx.ExecContext(c, query, productID[item.SKU], "out", item.Qty, "Out From Order "+strconv.Itoa(order.ID))
		if err != nil || row == nil {
			c.JSON(http.StatusConflict, util.ResponseMessage(409, "Error Add Movement ", err.Error()))
			return

		}

	}
	tx.Commit()
	c.JSON(http.StatusOK, util.ResponseMessage(200, "Success", order))
}

func CancelOrder(c *gin.Context) {
	var order model.SalesOrder
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Order Not Found", nil))
		return
	}
	query := "SELECT id,status FROM sales_orders where id = $1"
	err := config.Database.QueryRowContext(c, query, id).Scan(&order.ID, &order.Status)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Order Not Found", nil))
		return
	}
	if order.Status != "CREATED" {
		c.JSON(http.StatusConflict, util.ResponseMessage(409, "Order Already Canceled", nil))
		return
	}
	query = "SELECT sku , qty from sales_order_items where order_id = $1"
	result, err := config.Database.QueryContext(c, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Order Not Found", nil))
		return
	}
	for result.Next() {
		var item model.SalesOrderItem
		if err := result.Scan(&item.SKU, &item.Qty); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		config.Database.ExecContext(c, `UPDATE products SET stock = stock + $1 WHERE sku = $2`,
			item.Qty, item.SKU)
	}
	row, err := config.Database.ExecContext(c, `UPDATE sales_orders SET status = 'CANCELLED' , cancelled_at = now() WHERE id = $1`,
		order.ID)

	if err != nil && row != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, util.ResponseMessage(200, "Success Cancel Order "+strconv.Itoa(order.ID), nil))
}

func GetOrderByID(c *gin.Context) {
	var order model.SalesOrder
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Order Not Found", nil))
		return
	}
	query := "SELECT id,status,customer,total,created_at,cancelled_at FROM sales_orders where id = $1"
	err := config.Database.QueryRowContext(c, query, id).Scan(&order.ID, &order.Status, &order.Customer,
		&order.Total, &order.CreatedAt, &order.CancelledAt)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Order Not Found", nil))
		return
	}
	query = "SELECT id,sku , qty,unit_price from sales_order_items where order_id = $1"
	result, err := config.Database.QueryContext(c, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, util.ResponseMessage(404, "Order Not Found", nil))
		return
	}
	for result.Next() {
		var item model.SalesOrderItem
		if err := result.Scan(&item.ID, &item.SKU, &item.Qty, &item.UnitPrice); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		order.Items = append(order.Items, item)
	}
	c.JSON(http.StatusOK, util.ResponseMessage(200, "", order))
}
