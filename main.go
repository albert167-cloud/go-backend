// Your program should do the following:

// Prompt the user to enter their mobile money number
// Prompt the user to enter an amount
// Prompt the user to enter a description
// Wait for the user to complete the transaction
// Print the final status of the transaction
// It's important that you do not hard code the API key in your code (this could be a security risk). Instead create a file in the same directory as your main file called .env and add the following contents:

// API_KEY="your-api-key"
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var apiKey, baseURL string

func main() {
	godotenv.Load()
	apiKey = os.Getenv("API_KEY")
	baseURL = os.Getenv("BASE_URL")
	if apiKey == "" {
		fmt.Println("API_KEY is not set")
		os.Exit(1)
	}
	if baseURL == "" {
		baseURL = "https://demo.campay.net/api"
	}

	router := gin.Default()
	router.POST("/transaction", startTransaction)
	router.GET("/transaction/:reference", checkStatus)
	router.Run(":8080")
}

// call Campay and return the raw response
func callCampay(method, path string, body []byte) ([]byte, int, error) {
	req, _ := http.NewRequest(method, baseURL+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Token "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return data, resp.StatusCode, nil
}

// POST /transaction
func startTransaction(c *gin.Context) {
	var in struct {
		MobileMoneyNumber string `json:"mobile_money_number" binding:"required"`
		Amount            int    `json:"amount" binding:"required,gt=0"`
		Description       string `json:"description" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	body, _ := json.Marshal(map[string]string{
		"amount":             strconv.Itoa(in.Amount),
		"from":               in.MobileMoneyNumber,
		"description":        in.Description,
		"external_reference": strconv.FormatInt(time.Now().UnixNano(), 10),
	})

	data, status, err := callCampay("POST", "/collect/", body)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	c.Data(status, "application/json", data)
}

// GET /transaction/:reference
func checkStatus(c *gin.Context) {
	data, status, err := callCampay("GET", "/transaction/"+c.Param("reference")+"/", nil)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	c.Data(status, "application/json", data)
}