package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

const faucetURL = "https://api.chainstack.com/v1/faucet/sepolia"

type FaucetResp struct {
	AmountSent   string `json:"amountSent"`
	Transaction  string `json:"transaction"`
	ErrorMessage string `json:"error,omitempty"`
}

func init() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment")
	}
}

func main() {
	// Load values from env
	apiKey := os.Getenv("CHAINSTACK_API_KEY")
	wallet := os.Getenv("SEPOLIA_WALLET")

	if apiKey == "" || wallet == "" {
		log.Fatal("Set CHAINSTACK_API_KEY and SEPOLIA_WALLET in your environment")
	}

	// Build request body
	reqBody, err := json.Marshal(map[string]string{
		"address": wallet,
	})
	if err != nil {
		log.Fatalf("marshal: %v", err)
	}

	// Create request
	req, err := http.NewRequest("POST", faucetURL, bytes.NewBuffer(reqBody))
	if err != nil {
		log.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	// Do request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("http do: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		log.Fatalf("faucet error %d: %s", resp.StatusCode, body)
	}

	var result FaucetResp
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatalf("unmarshal: %v", err)
	}

	// Print results
	fmt.Printf("Sent: %s wei\nTx: %s\n", result.AmountSent, result.Transaction)
}
