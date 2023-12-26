package tmdb

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type TmdbClient struct {
	client  *http.Client
	apiKey  string
	baseUrl string
}

func NewClient(apiKey string) *TmdbClient {

	return &TmdbClient{
		client:  http.DefaultClient,
		baseUrl: "https://api.themoviedb.org/3",
		apiKey:  apiKey,
	}
}

func (c *TmdbClient) GetMovie(id int64) (*Movie, error) {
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

func (c *TmdbClient) MovieChanges() ([]*Movie, error) {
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

func (c *TmdbClient) FetchMovies(page int64) (*MovieResultsPage, error) {
	req, err := c.createRequest("GET", fmt.Sprintf("/discover/movie?include_adult=false&sort_by=popularity.desc&page=%v", page))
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

func (c *TmdbClient) createRequest(method, path string) (*http.Request, error) {
	req, err := http.NewRequest(method, c.baseUrl+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("Authorization", "Bearer "+c.apiKey)
	return req, nil
}

func (c *TmdbClient) sendRequest(req *http.Request) ([]byte, error) {
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
