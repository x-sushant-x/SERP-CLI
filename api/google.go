package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"

	"github.com/x-sushant-x/serp_cli/models"
)

func getSearchAPIKeyAndEndpoint() (string, string) {
	apiKey := os.Getenv("SEARCH_API_KEY")
	if len(apiKey) == 0 {
		panic("SEARCH_API_KEY not present in env.")
	}

	apiEndpoint := os.Getenv("SEARCH_API_ENDPOINT")
	if len(apiKey) == 0 {
		panic("SEARCH_API_ENDPOINT not present in env.")
	}

	return apiKey, apiEndpoint
}

func CallGoogleAPI(query string) (*models.GoogleSearchResponse, error) {
	apiKey, endpoint := getSearchAPIKeyAndEndpoint()

	u, err := url.Parse(endpoint)
	if err != nil {
		panic(err)
	}

	queryParam := u.Query()
	queryParam.Add("api_key", apiKey)
	queryParam.Add("engine", "google")
	queryParam.Add("q", query)
	u.RawQuery = queryParam.Encode()

	resp, err := http.Get(u.String())
	if err != nil {
		panic(err)
	}

	if resp.StatusCode != http.StatusOK {
		panic("Non 200 status code from SearchApi")
	}

	var googleResp models.GoogleSearchResponse

	err = json.NewDecoder(resp.Body).Decode(&googleResp)
	if err != nil {
		panic(err)
	}

	return &googleResp, nil
}
