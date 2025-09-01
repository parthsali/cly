package embedding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

type embedRequest struct {
	Model string      `json:"model"`
	Input interface{} `json:"input"` 
}


type embedResponse struct {
	Embeddings [][]float64 `json:"embeddings"`
}


func (c *Client) Embed(text string) ([]float64, error) {
	vectors, err := c.EmbedBatch([]string{text})
	if err != nil {
		return nil, err
	}
	return vectors[0], nil
}


func (c *Client) EmbedBatch(inputs []string) ([][]float64, error) {
	reqBody := embedRequest{
		Model: c.model,
		Input: inputs,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Post(c.baseURL+"/api/embed", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama error: %s", string(b))
	}

	var result embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Embeddings, nil
}
