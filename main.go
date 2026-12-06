package main

import (
	//"fmt"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"time"
	//"golang.org/x/text/message"
)

type websiteResult struct {
	URL            string  `json:"url"`
	Status         string  `json:"status"`
	ResponseTimeMs float64 `json:"responseTimeMs"`
}

func checkWebsite(url string) (websiteResult, error) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	start := time.Now()

	response, err := client.Get(url)
	duration := time.Since(start)
	if err != nil {
		return websiteResult{}, err
	}
	defer response.Body.Close()

	result := websiteResult{
		URL:            url,
		Status:         response.Status,
		ResponseTimeMs: float64(duration.Microseconds()) / 1000,
	}
	return result, nil

}

func JSONError(w http.ResponseWriter, Status int, message string) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(Status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

type checkRequest struct {
	URL string `json:"url"`
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		JSONError(w, http.StatusMethodNotAllowed, "use POST")
		return
	}

	var request checkRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		JSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	parsedURL, err := url.ParseRequestURI(request.URL)
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		JSONError(w, http.StatusBadGateway, "Enter a valid http or https url")
		return
	}

	result, err := checkWebsite(request.URL)
	if err != nil {
		log.Println("website check failed:", err)
		JSONError(w, http.StatusBadGateway, "website check failed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Println("could not encode response", err)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/check", checkHandler)
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("pulse API running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

	/*
		urls :=[]string{
			"https://example.com",
			"https://google.com",
			"https://github.com",
		}

		for _,url := range urls{
			result,err := checkWebsite(url)

			if err != nil{
				fmt.Println("website check failed")
				continue
			}

			fmt.Printf("website %s\n",result.URL)
			fmt.Printf("status %s\n",result.status)
			fmt.Printf("response time %s\n",result.ResponseTime)
			fmt.Println()
		}
	*/
}
