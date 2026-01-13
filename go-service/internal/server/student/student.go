package student

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go-service/internal/models"
)

type Client struct {
	BaseURL        string
	HTTPClient     *http.Client
	JWTAccessToken string
}

func NewClient(baseURL, jwtAccessToken string) *Client {
	return &Client{
		BaseURL:        baseURL,
		JWTAccessToken: jwtAccessToken,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetByID fetches student data from the Node.js backend API
func (c *Client) GetByID(studentID string) (*models.Student, error) {
	url := fmt.Sprintf("%s/api/v1/students/%s", c.BaseURL, studentID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Add JWT token to Authorization header if provided
	if c.JWTAccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.JWTAccessToken)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var student models.Student
	if err := json.Unmarshal(body, &student); err != nil {
		return nil, fmt.Errorf("failed to unmarshal student data: %w", err)
	}

	return &student, nil
}
