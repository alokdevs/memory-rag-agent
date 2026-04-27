package mcp

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Client struct {
	url string
}

func NewClient() *Client {
	return &Client{
		url: "http://localhost:8080",
	}
}

func (c *Client) Invoke(
	tool string,
	input string,
) (string, error) {

	req := InvokeRequest{
		Tool:  tool,
		Input: input,
	}

	b, _ := json.Marshal(req)

	resp, err := http.Post(
		c.url+"/invoke",
		"application/json",
		bytes.NewBuffer(b),
	)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	var out map[string]string

	json.NewDecoder(
		resp.Body,
	).Decode(&out)

	return out["result"], nil
}
