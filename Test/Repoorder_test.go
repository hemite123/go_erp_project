package test

import (
	config "WebService/Config"
	repository "WebService/Repository"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAddOrderRace(t *testing.T) {
	router := gin.Default()
	router.POST("/orders", repository.AddOrder)
	config.DBLoader(".env.test")

	const requests = 20

	var wg sync.WaitGroup
	var success atomic.Int32
	var conflict atomic.Int32
	var otherErrors atomic.Int32

	for i := 0; i < requests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			body := `{
    		"customer": "Customer A",
    		"items": [
        		{
           		 	"sku": "AA325235342",
            		"qty": 1
        			},
					{
           		 	"sku": "A22",
            		"qty": 1
        			}
    			]
			}`

			req := httptest.NewRequest(
				http.MethodPost,
				"/orders",
				strings.NewReader(body),
			)

			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			switch w.Code {
			case http.StatusOK:
				success.Add(1)

			case http.StatusConflict:
				conflict.Add(1)

			default:
				otherErrors.Add(1)
			}
		}()
	}

	wg.Wait()

	t.Log("Success:", success.Load())
	t.Log("Conflict:", conflict.Load())
	t.Log("Other errors:", otherErrors.Load())

}

func TestUpdateProductIn(t *testing.T) {
	router := gin.Default()
	router.POST("/addProduct/:id/stock", repository.UpdateProductStockByID)
	config.DBLoader(".env.test")

	var success atomic.Int32
	var conflict atomic.Int32
	var otherErrors atomic.Int32

	body := `{
    			"type": "in",
            	"qty": 3
			}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/addProduct/17/stock",
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	switch w.Code {
	case http.StatusOK:
		success.Add(1)

	case http.StatusConflict:
		conflict.Add(1)

	default:
		otherErrors.Add(1)
	}

	t.Log("Success:", success.Load())
	t.Log("Conflict:", conflict.Load())
	t.Log("Other errors:", otherErrors.Load())

}

func TestUpdateProductOut(t *testing.T) {
	router := gin.Default()
	router.POST("/addProduct/:id/stock", repository.UpdateProductStockByID)
	config.DBLoader(".env.test")

	var success atomic.Int32
	var conflict atomic.Int32
	var otherErrors atomic.Int32

	body := `{
    			"type": "out",
            		"qty": 4
			}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/addProduct/17/stock",
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	switch w.Code {
	case http.StatusOK:
		success.Add(1)

	case http.StatusConflict:
		conflict.Add(1)

	default:
		otherErrors.Add(1)
	}

	t.Log("Success:", success.Load())
	t.Log("Conflict:", conflict.Load())
	t.Log("Other errors:", otherErrors.Load())

}
