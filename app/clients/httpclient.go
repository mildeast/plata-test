package clients

import (
    "net/http"
    "time"
)

type HTTPClient struct {
    BaseURL    string
    Client     *http.Client
}

func NewHTTPClient(baseURL string) *HTTPClient {
    return &HTTPClient{
        BaseURL: baseURL,
        Client: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}
