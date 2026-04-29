package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Student holds the data returned by GET /api/v1/students/:id
type Student struct {
	ID                 int     `json:"id"`
	Name               string  `json:"name"`
	Email              string  `json:"email"`
	SystemAccess       bool    `json:"systemAccess"`
	Phone              *string `json:"phone"`
	Gender             *string `json:"gender"`
	DOB                *string `json:"dob"`
	Class              *string `json:"class"`
	Section            *string `json:"section"`
	Roll               *string `json:"roll"`
	FatherName         *string `json:"fatherName"`
	FatherPhone        *string `json:"fatherPhone"`
	MotherName         *string `json:"motherName"`
	MotherPhone        *string `json:"motherPhone"`
	GuardianName       *string `json:"guardianName"`
	GuardianPhone      *string `json:"guardianPhone"`
	RelationOfGuardian *string `json:"relationOfGuardian"`
	CurrentAddress     *string `json:"currentAddress"`
	PermanentAddress   *string `json:"permanentAddress"`
	AdmissionDate      *string `json:"admissionDate"`
	ReporterName       *string `json:"reporterName"`
}

// NodeClient manages auth state and communication with the Node.js backend.
// We manage cookies manually instead of using a cookie jar because the backend
// sets cookies with Secure=true, which Go's jar won't send over plain HTTP.
type NodeClient struct {
	baseURL       string
	adminEmail    string
	adminPassword string
	httpClient    *http.Client
	// manually stored cookies from login
	accessToken  string
	refreshToken string
	csrfToken    string
	mu           sync.Mutex
	loggedIn     bool
}

func NewNodeClient(baseURL, email, password string) *NodeClient {
	return &NodeClient{
		baseURL:       baseURL,
		adminEmail:    email,
		adminPassword: password,
		httpClient:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *NodeClient) ensureLoggedIn() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.loggedIn {
		return nil
	}
	return c.login()
}

// login POSTs credentials and captures auth cookies manually.
func (c *NodeClient) login() error {
	body, _ := json.Marshal(map[string]string{
		"username": c.adminEmail,
		"password": c.adminPassword,
	})

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v1/auth/login", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed (%d): %s", resp.StatusCode, string(b))
	}

	// Extract the three cookies we need to replay on future requests.
	for _, cookie := range resp.Cookies() {
		switch cookie.Name {
		case "accessToken":
			c.accessToken = cookie.Value
		case "refreshToken":
			c.refreshToken = cookie.Value
		case "csrfToken":
			c.csrfToken = cookie.Value
		}
	}

	if c.accessToken == "" || c.refreshToken == "" || c.csrfToken == "" {
		return fmt.Errorf("missing auth cookies after login (access=%v refresh=%v csrf=%v)",
			c.accessToken != "", c.refreshToken != "", c.csrfToken != "")
	}

	c.loggedIn = true
	return nil
}

// addAuth injects the stored auth cookies and CSRF header into a request.
func (c *NodeClient) addAuth(req *http.Request) {
	req.AddCookie(&http.Cookie{Name: "accessToken", Value: c.accessToken})
	req.AddCookie(&http.Cookie{Name: "refreshToken", Value: c.refreshToken})
	req.Header.Set("X-CSRF-Token", c.csrfToken)
}

// fetchStudent calls GET /api/v1/students/:id with the active session.
func (c *NodeClient) fetchStudent(id string) (*Student, error) {
	if err := c.ensureLoggedIn(); err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}

	student, status, err := c.doFetchStudent(id)
	if err != nil {
		return nil, err
	}

	// On 401 reset session and retry once.
	if status == http.StatusUnauthorized {
		c.mu.Lock()
		c.loggedIn = false
		c.mu.Unlock()

		if err := c.ensureLoggedIn(); err != nil {
			return nil, fmt.Errorf("re-auth: %w", err)
		}
		student, status, err = c.doFetchStudent(id)
		if err != nil {
			return nil, err
		}
	}

	if status == http.StatusNotFound {
		return nil, nil
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from Node.js API", status)
	}
	return student, nil
}

func (c *NodeClient) doFetchStudent(id string) (*Student, int, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/v1/students/"+id, nil)
	if err != nil {
		return nil, 0, err
	}
	c.addAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("fetch student: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, nil
	}

	var student Student
	if err := json.NewDecoder(resp.Body).Decode(&student); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("decode student: %w", err)
	}
	return &student, resp.StatusCode, nil
}
