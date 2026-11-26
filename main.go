// Your program should do the following:

// Prompt the user to enter their mobile money number
// Prompt the user to enter an amount
// Prompt the user to enter a description
// Wait for the user to complete the transaction
// Print the final status of the transaction
// It's important that you do not hard code the API key in your code (this could be a security risk). Instead create a file in the same directory as your main file called .env and add the following contents:

// API_KEY="your-api-key"
// add comments in between the codes

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var apiKey, baseURL string

func main() {
	// Load credentials and the Campay endpoint from the local .env file.
	godotenv.Load()
	apiKey = cleanKey(os.Getenv("API_KEY"))
	baseURL = strings.TrimRight(strings.TrimSpace(os.Getenv("BASE_URL")), "/")
	if apiKey == "" {
		fmt.Println("API_KEY is not set")
		os.Exit(1)
	}
	if baseURL == "" {
		fmt.Println("BASE_URL is not set")
		os.Exit(1)
	}
	// Log only the key length so the secret itself is never printed.
	fmt.Println("key length:", len(apiKey), "| url:", baseURL)

	// Register the endpoints for creating and checking transactions.
	router := gin.Default()
	router.POST("/transaction", startTransaction)
	router.GET("/transaction/:reference", checkStatus)
	router.Run("localhost:8080")
}

// remove spaces, quotes and an accidental "Token " prefix
func cleanKey(k string) string {
	// Normalize common formatting mistakes in environment variable values.
	k = strings.TrimSpace(k)
	k = strings.Trim(k, `"'`)
	k = strings.TrimPrefix(k, "Token ")
	return strings.TrimSpace(k)
}

// call Campay and return the raw response
func callCampay(method, path string, body []byte) ([]byte, int, error) {
	// Include a JSON request body only when the caller provides one.
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, baseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Token "+apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Bound the wait in case the payment provider is slow or unavailable.
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	// Keep provider error details available for local troubleshooting.
	if resp.StatusCode >= 400 {
		fmt.Println("Campay error", resp.StatusCode, "from", method, baseURL+path, "->", string(data))
	}
	return data, resp.StatusCode, nil
}

// POST /transaction
func startTransaction(c *gin.Context) {
	// Validate the fields required to initiate a mobile-money collection.
	var in struct {
		MobileMoneyNumber string `json:"mobile_money_number" binding:"required"`
		Amount            int    `json:"amount" binding:"required,gt=0"`
		Description       string `json:"description" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Remove common phone-number formatting before sending it to Campay.
	phone := strings.NewReplacer("+", "", " ", "").Replace(in.MobileMoneyNumber)

	// Build the provider payload and generate a unique external reference.
	body, _ := json.Marshal(map[string]string{
		"amount":             strconv.Itoa(in.Amount),
		"from":               phone,
		"description":        in.Description,
		"external_reference": strconv.FormatInt(time.Now().UnixNano(), 10),
	})

	data, status, err := callCampay("POST", "/collect/", body)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	// Return Campay's response and status code to the API caller.
	c.Data(status, "application/json", data)
}

// GET /transaction/:reference
func checkStatus(c *gin.Context) {
	// Forward the supplied reference to Campay to retrieve its current status.
	data, status, err := callCampay("GET", "/transaction/"+c.Param("reference")+"/", nil)
	if err != nil {
		c.JSON(502, gin.H{"error": err.Error()})
		return
	}
	// Relay the provider's status result to the API caller.
	c.Data(status, "application/json", data)
}
