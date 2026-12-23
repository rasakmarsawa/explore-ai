package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type saleRow struct {
	Date         string  `json:"date"`
	CustomerID   string  `json:"customer_id"`
	CustomerName string  `json:"customer_name"`
	SalesTotal   float64 `json:"sales_total"`
}

var salesData = generateSalesRows()

func Sales(c *gin.Context) {
	c.JSON(http.StatusOK, salesData)
}

func generateSalesRows() []saleRow {
	names := []string{
		"Alice", "Bob", "Carol", "David", "Eve", "Frank", "Grace", "Hank",
		"Ivy", "Jack", "Karen", "Leo", "Mia", "Nate", "Olivia", "Paul",
		"Quinn", "Rachel", "Sam", "Tina", "Victor", "Wendy", "Xander", "Yara", "Zack",
	}

	rows := make([]saleRow, 0, 100)
	for i := 1; i <= 100; i++ {
		day := i
		month := 1
		if day > 31 {
			day -= 31
			month = 2
		}
		if day > 28 {
			day -= 28
			month = 3
		}
		if day > 31 {
			day -= 31
			month = 4
		}

		date := fmt.Sprintf("%04d-%02d-%02d", 2026, month, day)
		customerID := fmt.Sprintf("C%03d", i)
		customerName := names[(i-1)%len(names)]
		salesTotal := float64((i*73)%500) + float64((i*17)%100)/100.0

		rows = append(rows, saleRow{
			Date:         date,
			CustomerID:   customerID,
			CustomerName: customerName,
			SalesTotal:   salesTotal,
		})
	}
	return rows
}
