// Package eduuw is the WhatsApp Business API client for the eduuw edge.
// Core messaging: messages, templates, broadcasts, contacts.
package eduuw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.eduue.com.br/ext/v1/whatsapp"

// APIError is returned for non-2xx responses.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("eduuw: %d: %s", e.Status, e.Message) }

// Client is the eduuw API client.
type Client struct {
	apiKey   string
	tenantID string
	baseURL  string
	http     *http.Client

	Messages   *Messages
	Templates  *Templates
	Broadcasts *Broadcasts
	Contacts   *Contacts
}

// Option configures the client.
type Option func(*Client)

func WithTenantID(t string) Option   { return func(c *Client) { c.tenantID = t } }
func WithBaseURL(u string) Option    { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// NewClient builds a client with the given API key (vtk_live_...).
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{apiKey: apiKey, baseURL: DefaultBaseURL, http: &http.Client{Timeout: 30 * time.Second}}
	for _, o := range opts {
		o(c)
	}
	c.Messages = &Messages{c}
	c.Templates = &Templates{c}
	c.Broadcasts = &Broadcasts{c}
	c.Contacts = &Contacts{c}
	return c
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+"/"+strings.TrimLeft(path, "/"), rdr)
	if err != nil {
		return err
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Client", "eduuw-sdk-go")
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-ID", c.tenantID)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		var e struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &e) == nil {
			if e.Error != "" {
				msg = e.Error
			} else if e.Message != "" {
				msg = e.Message
			}
		}
		return &APIError{Status: resp.StatusCode, Message: msg}
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// ---- resources ----

type Messages struct{ c *Client }

// SendText sends a free-form text (requires an open 24h window).
func (m *Messages) SendText(ctx context.Context, to, content string) (map[string]any, error) {
	var out map[string]any
	err := m.c.do(ctx, "POST", "messages/text", map[string]any{"to": to, "content": content}, &out)
	return out, err
}

// SendTemplate starts a conversation with an approved template.
func (m *Messages) SendTemplate(ctx context.Context, to, templateName, language string, parameters map[string]string) (map[string]any, error) {
	if language == "" {
		language = "pt_BR"
	}
	var out map[string]any
	err := m.c.do(ctx, "POST", "messages/template", map[string]any{
		"to": to, "template_name": templateName, "language": language, "parameters": parameters,
	}, &out)
	return out, err
}

// SendMedia sends media by previously-uploaded media id. typ: image|video|document|audio.
func (m *Messages) SendMedia(ctx context.Context, to, typ, mediaID, caption string) (map[string]any, error) {
	var out map[string]any
	err := m.c.do(ctx, "POST", "messages/media", map[string]any{"to": to, "type": typ, "media_id": mediaID, "caption": caption}, &out)
	return out, err
}

// SendInteractive sends a raw Meta interactive object (buttons/list).
func (m *Messages) SendInteractive(ctx context.Context, to string, interactive map[string]any) (map[string]any, error) {
	var out map[string]any
	err := m.c.do(ctx, "POST", "messages/interactive", map[string]any{"to": to, "interactive": interactive}, &out)
	return out, err
}

func (m *Messages) Status(ctx context.Context, messageID string) (map[string]any, error) {
	var out map[string]any
	err := m.c.do(ctx, "GET", "messages/"+url.PathEscape(messageID)+"/status", nil, &out)
	return out, err
}

type Templates struct{ c *Client }

func (t *Templates) List(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := t.c.do(ctx, "GET", "templates", nil, &out)
	return out, err
}

type TemplateInput struct {
	Name       string `json:"name"`
	Language   string `json:"language"`
	Category   string `json:"category"`
	Body       string `json:"body"`
	FooterText string `json:"footerText,omitempty"`
}

func (t *Templates) Create(ctx context.Context, in TemplateInput) (map[string]any, error) {
	var out map[string]any
	err := t.c.do(ctx, "POST", "templates", in, &out)
	return out, err
}

func (t *Templates) Generate(ctx context.Context, prompt, category, language string) (map[string]any, error) {
	if category == "" {
		category = "UTILITY"
	}
	if language == "" {
		language = "pt_BR"
	}
	var out map[string]any
	err := t.c.do(ctx, "POST", "templates/generate", map[string]any{"prompt": prompt, "category": category, "language": language}, &out)
	return out, err
}

func (t *Templates) Delete(ctx context.Context, name string) error {
	return t.c.do(ctx, "DELETE", "templates/"+url.PathEscape(name), nil, nil)
}

type Broadcasts struct{ c *Client }

type BroadcastInput struct {
	Name         string   `json:"name,omitempty"`
	TemplateName string   `json:"template_name"`
	Language     string   `json:"language,omitempty"`
	Recipients   []string `json:"recipients"`
	ScheduledAt  string   `json:"scheduled_at"`
}

func (b *Broadcasts) List(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := b.c.do(ctx, "GET", "broadcasts", nil, &out)
	return out, err
}

func (b *Broadcasts) Create(ctx context.Context, in BroadcastInput) (map[string]any, error) {
	if in.Language == "" {
		in.Language = "pt_BR"
	}
	var out map[string]any
	err := b.c.do(ctx, "POST", "broadcasts", in, &out)
	return out, err
}

func (b *Broadcasts) Cancel(ctx context.Context, id string) error {
	return b.c.do(ctx, "DELETE", "broadcasts/"+url.PathEscape(id), nil, nil)
}

type Contacts struct{ c *Client }

type Contact struct {
	Phone string   `json:"phone"`
	Name  string   `json:"name,omitempty"`
	Tags  []string `json:"tags,omitempty"`
}

func (ct *Contacts) List(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := ct.c.do(ctx, "GET", "contacts", nil, &out)
	return out, err
}

func (ct *Contacts) Upsert(ctx context.Context, contacts []Contact) (map[string]any, error) {
	var out map[string]any
	err := ct.c.do(ctx, "POST", "contacts", map[string]any{"contacts": contacts}, &out)
	return out, err
}

func (ct *Contacts) Delete(ctx context.Context, phone string) error {
	return ct.c.do(ctx, "DELETE", "contacts/"+url.PathEscape(phone), nil, nil)
}
