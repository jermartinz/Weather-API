package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func WeatherHandler(w http.ResponseWriter, r *http.Request) {

	var city string = r.URL.Query().Get("city")
	if city == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("The city parameter is missing."))
		return
	}

	apiKey := os.Getenv("WEATHER_API_KEY")

	if apiKey == "" {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("API key not found or configured"))
		return
	}
	url := fmt.Sprintf("https://weather.visualcrossing.com/VisualCrossingWebServices/rest/services/timeline/%s?key=%s", city, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error in API Weather query"))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error reading response"))
		return
	}
	w.Header().Set("Content-type", "application/json")
	w.Write(body)
}

func main() {

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error to load env")
	}
	apiKey := os.Getenv("WEATHER_API_KEY")
	fmt.Printf("API Key loaded: %t (length: %d)\n", apiKey != "", len(apiKey))
	http.HandleFunc("/weather", WeatherHandler)

	fmt.Println("Server started at http://localhost:8080")
	fmt.Println("CTRL + C to exit")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Error to start sever: ", err)
	}
}
