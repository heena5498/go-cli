package api

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

type Client struct {
    BaseURL    string
    HTTPClient *http.Client
}

func NewClient(baseURL string) *Client {
    return &Client{BaseURL: baseURL, HTTPClient: &http.Client{}}
}

func (c *Client) Get(path string) ([]byte, error) {
    resp, err := c.HTTPClient.Get(c.BaseURL + path)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    return io.ReadAll(resp.Body)
}

func (c *Client) Post(path string, payload any) ([]byte, error) {
    body, _ := json.Marshal(payload)
    resp, err := c.HTTPClient.Post(c.BaseURL+path, "application/json", bytes.NewBuffer(body))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 400 {
        return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
    }
    return io.ReadAll(resp.Body)
}

func (c *Client) Delete(path string) error {
    req, _ := http.NewRequest(http.MethodDelete, c.BaseURL+path, nil)
    resp, err := c.HTTPClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 400 {
        return fmt.Errorf("HTTP %d", resp.StatusCode)
    }
    return nil
}
