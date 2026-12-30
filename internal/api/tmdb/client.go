package tmdb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultBaseUrl = "https://api.themoviedb.org/3"

type Client struct {
	client  *http.Client
	apiKey  string
	baseUrl string
}

func NewClient(apiKey string) *Client {
	baseUrl := os.Getenv("TMDB__BaseUrl")
	if baseUrl == "" {
		baseUrl = defaultBaseUrl
	}
	baseUrl = strings.TrimRight(baseUrl, "/")

	return &Client{
		client:  http.DefaultClient,
		baseUrl: baseUrl,
		apiKey:  apiKey,
	}
}

func (c *Client) GetMovie(id int64) (*Movie, error) {
	req, err := c.createRequest("GET", fmt.Sprintf("/movie/%v", id))
	if err != nil {
		return nil, err
	}
	resp, err := c.sendRequest(req)
	if err != nil {
		return nil, err
	}
	var m *Movie
	err = json.Unmarshal(resp, &m)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (c *Client) MovieChanges() ([]*Movie, error) {
	// fetches the latest movie changes in the past 24 hours.
	req, err := c.createRequest("GET", "/movie/changes")
	if err != nil {
		return nil, err
	}
	resp, err := c.sendRequest(req)
	if err != nil {
		return nil, err
	}
	var movieChanges *MovieChanges
	err = json.Unmarshal(resp, &movieChanges)
	if err != nil {
		return nil, err
	}
	return movieChanges.Results, nil
}

func (c *Client) FetchMovies(page int64, dateFrom time.Time, dateTo time.Time) (*MovieResultsPage, error) {
	req, err := c.createRequest("GET",
		fmt.Sprintf("/discover/movie?include_adult=false&sort_by=popularity.desc&release_date.gte=%s&release_date.lte=%s&page=%v", dateFrom.Format(time.DateOnly), dateTo.Format(time.DateOnly), page))
	if err != nil {
		return nil, err
	}
	resp, err := c.sendRequest(req)
	if err != nil {
		return nil, err
	}
	var movieResults *MovieResultsPage
	err = json.Unmarshal(resp, &movieResults)
	if err != nil {
		return nil, err
	}
	return movieResults, nil
}

func (c *Client) FetchSimilarMovies(id int64) ([]*Movie, error) {
	req, err := c.createRequest("GET", fmt.Sprintf("/movie/%v/recommendations", id))
	if err != nil {
		return nil, err
	}
	resp, err := c.sendRequest(req)
	if err != nil {
		return nil, err
	}
	var movieResults *MovieResultsPage
	err = json.Unmarshal(resp, &movieResults)
	if err != nil {
		return nil, err
	}
	return movieResults.Results, nil
}

func (c *Client) createRequest(method, path string) (*http.Request, error) {
	req, err := http.NewRequest(method, c.baseUrl+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("Authorization", "Bearer "+c.apiKey)
	return req, nil
}

func (c *Client) sendRequest(req *http.Request) ([]byte, error) {
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
