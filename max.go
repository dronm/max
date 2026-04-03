// Package max provides methods to send messages through the MAX Bot API.
package max

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defMaxIdleConns        = 100
	defIdleConnTimeout     = 90 * time.Second
	defTLSHandshakeTimeout = 10 * time.Second
	defHTTPTimeout         = 30 * time.Second
)

const apiMessagesURL = "https://platform-api.max.ru/messages"

const (
	TextFormatMarkdown = "markdown"
	TextFormatHTML     = "html"
)

type HTTPTransportConfig struct {
	MaxIdleConns        int
	IdleConnTimeout     time.Duration
	TLSHandshakeTimeout time.Duration
}

type SendTextParams struct {
	ChatID             int64
	UserID             int64
	Text               string
	Notify             *bool
	Format             string
	DisableLinkPreview *bool
}

type sendMessageRequest struct {
	Text   string `json:"text"`
	Notify *bool  `json:"notify,omitempty"`
	Format string `json:"format,omitempty"`
}

type apiErrorResponse struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description"`
}

func SendText(
	botToken string,
	params SendTextParams,
	httpTransportCfg *HTTPTransportConfig,
) ([]byte, error) {
	if botToken == "" {
		return nil, errors.New("empty bot token")
	}
	if params.Text == "" {
		return nil, errors.New("empty text")
	}

	hasChatID := params.ChatID > 0
	hasUserID := params.UserID > 0

	if hasChatID == hasUserID {
		return nil, errors.New("exactly one of ChatID or UserID must be set")
	}

	if params.Format != "" &&
		params.Format != TextFormatMarkdown &&
		params.Format != TextFormatHTML {
		return nil, fmt.Errorf("unsupported format: %s", params.Format)
	}

	query := url.Values{}
	if hasChatID {
		query.Set("chat_id", fmt.Sprintf("%d", params.ChatID))
	}
	if hasUserID {
		query.Set("user_id", fmt.Sprintf("%d", params.UserID))
	}
	if params.DisableLinkPreview != nil {
		query.Set("disable_link_preview", fmt.Sprintf("%t", *params.DisableLinkPreview))
	}

	body := sendMessageRequest{
		Text:   params.Text,
		Notify: params.Notify,
		Format: params.Format,
	}

	return RequestJSON(
		botToken,
		http.MethodPost,
		apiMessagesURL,
		query,
		body,
		httpTransportCfg,
	)
}

func RequestJSON(
	botToken string,
	method string,
	endpoint string,
	query url.Values,
	body any,
	httpTransportCfg *HTTPTransportConfig,
) ([]byte, error) {
	if botToken == "" {
		return nil, errors.New("empty bot token")
	}
	if endpoint == "" {
		return nil, errors.New("empty endpoint")
	}

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	u := endpoint
	if encoded := query.Encode(); encoded != "" {
		u += "?" + encoded
	}

	transpCfg := HTTPTransportConfig{
		MaxIdleConns:        defMaxIdleConns,
		IdleConnTimeout:     defIdleConnTimeout,
		TLSHandshakeTimeout: defTLSHandshakeTimeout,
	}
	if httpTransportCfg != nil {
		if httpTransportCfg.MaxIdleConns > 0 {
			transpCfg.MaxIdleConns = httpTransportCfg.MaxIdleConns
		}
		if httpTransportCfg.IdleConnTimeout > 0 {
			transpCfg.IdleConnTimeout = httpTransportCfg.IdleConnTimeout
		}
		if httpTransportCfg.TLSHandshakeTimeout > 0 {
			transpCfg.TLSHandshakeTimeout = httpTransportCfg.TLSHandshakeTimeout
		}
	}

	client := newHTTPClient(transpCfg)

	req, err := http.NewRequest(method, u, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", botToken)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Close = true

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return respBody, nil
	}

	apiErr := apiErrorResponse{}
	_ = json.Unmarshal(respBody, &apiErr)

	errMsg := firstNonEmpty(apiErr.Message, apiErr.Description, string(respBody))

	switch resp.StatusCode {
	case http.StatusBadRequest:
		return respBody, fmt.Errorf("http error: 400, %s", errMsg)
	case http.StatusUnauthorized:
		return respBody, fmt.Errorf("http error: 401, %s", errMsg)
	case http.StatusNotFound:
		return respBody, fmt.Errorf("http error: 404, %s", errMsg)
	case http.StatusMethodNotAllowed:
		return respBody, fmt.Errorf("http error: 405, %s", errMsg)
	case http.StatusTooManyRequests:
		return respBody, fmt.Errorf("http error: 429, %s", errMsg)
	case http.StatusServiceUnavailable:
		return respBody, fmt.Errorf("http error: 503, %s", errMsg)
	default:
		return respBody, fmt.Errorf("http error: %d, %s", resp.StatusCode, errMsg)
	}
}

func newHTTPClient(transportConfig HTTPTransportConfig) *http.Client {
	transport := &http.Transport{
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        transportConfig.MaxIdleConns,
		IdleConnTimeout:     transportConfig.IdleConnTimeout,
		TLSHandshakeTimeout: transportConfig.TLSHandshakeTimeout,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   defHTTPTimeout,
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
