package googlecontactsfeed

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/tekkamanendless/httperror"
	"github.com/tekkamanendless/restapiclient"
)

// Client is a client for the legacy Google Contacts API.
type Client struct {
	config     ClientConfig
	restClient restapiclient.Client
}

// NewClient creates a new Client.
func NewClient(opts ...ClientOption) *Client {
	config := ClientConfig{
		HTTPClient: &http.Client{},
	}
	for _, opt := range opts {
		opt(&config)
	}

	restOptions := []restapiclient.Option{
		restapiclient.OptionBaseURL("https://www.google.com/m8/feeds/contacts"),
		restapiclient.OptionHTTPClient(config.HTTPClient),
		restapiclient.OptionErrorHandler(func(response *http.Response) error {
			body, err := io.ReadAll(response.Body)
			if err != nil {
				return nil // Use the original error.
			}

			var errorResponse ErrorResponse
			err = json.Unmarshal(body, &errorResponse)
			if err != nil {
				return nil // Use the original error.
			}
			return fmt.Errorf("%w: %s: %s", httperror.ErrorFromStatus(response.StatusCode), errorResponse.Error.Status, errorResponse.Error.Message)
		}),
	}
	if config.AccessToken != "" {
		restOptions = append(restOptions, restapiclient.OptionHeader("Authorization", "Bearer "+config.AccessToken))
	}

	return &Client{
		config:     config,
		restClient: restapiclient.New(restOptions...),
	}
}

type UseXMLPrefix struct {
	_ string "api:\"bodyprefix:<?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n\""
}

type CreateContactInput struct {
	_      string `api:"httppath:/{domain}/full"`
	_      string `api:"httpmethod:POST"`
	_      string `header:"GData-Version:3.0"`
	_      string `header:"Content-Type:application/atom+xml"`
	Domain string `path:"domain"`
	UseXMLPrefix
	Body GoogleContact `api:"body"`
}

var _ = restapiclient.MustValidateRequestInput[CreateContactInput]()

// CreateContact creates a new contact in the Google Contacts API.
func (c *Client) CreateContact(ctx context.Context, contact GoogleContact) error {
	input := CreateContactInput{
		Domain: c.config.Domain,
		Body:   contact,
	}

	err := c.restClient.DoFull(ctx, input, nil)
	if err != nil {
		return fmt.Errorf("could not create contact: %w", err)
	}
	return nil
}

type DeleteContactInput struct {
	EditURL string `api:"httppath"`
	_       string `api:"httpmethod:DELETE"`
	_       string `header:"GData-Version:3.0"`
}

var _ = restapiclient.MustValidateRequestInput[DeleteContactInput]()

// DeleteContact deletes a contact from the Google Contacts API.
//
// If you have the edit URL, you can use the `DeleteContactByURL` method instead.
func (c *Client) DeleteContact(ctx context.Context, contact GoogleContact) error {
	editURL := contact.EditURL()
	if editURL == "" {
		return fmt.Errorf("could not find edit URL for contact %s", contact.ID)
	}

	slog.InfoContext(ctx, fmt.Sprintf("Deleting contact %s at %s", contact.ID, editURL))
	return c.DeleteContactByURL(ctx, editURL)
}

// DeleteContactByURL deletes a contact from the Google Contacts API by its edit URL.
//
// If you have a GoogleContact, you can use the `DeleteContact` method instead.
func (c *Client) DeleteContactByURL(ctx context.Context, editURL string) error {
	input := DeleteContactInput{
		EditURL: editURL,
	}

	err := c.restClient.DoFull(ctx, input, nil)
	if err != nil {
		return fmt.Errorf("could not delete contact: %w", err)
	}
	return nil
}

type GetContactsInput struct {
	_                  string `api:"httppath:/{domain}/full"`
	_                  string `api:"httpmethod:GET"`
	_                  string `header:"GData-Version:3.0"`
	Domain             string `path:"domain"`
	GetContactsOptions        // Roll in the query parameters.
}

var _ = restapiclient.MustValidateRequestInput[GetContactsInput]()

// GetContactsOptions is the options for the GetContacts method.
//
// See: https://developers.google.com/workspace/admin/domain-shared-contacts/contacts-query-parameters
type GetContactsOptions struct {
	MaxResults  uint           `query:"max-results,omitempty"`
	StartIndex  uint           `query:"start-index,omitempty"`
	UpdatedMin  QueryTimestamp `query:"updated-min,omitempty"`
	OrderBy     string         `query:"orderby,omitempty"`
	ShowDeleted bool           `query:"showdeleted,omitempty"`
	SortOrder   string         `query:"sortorder,omitempty"`
}

// GetContacts gets the contacts from the Google Contacts API.
//
// This handles pagination automatically.
//
// In the event of an HTTP error, you may use the `httperror` package to determine which kind.
// For example:
// - httperror.ErrAccessDenied
func (c *Client) GetContacts(ctx context.Context, GetContactsOptions GetContactsOptions) ([]GoogleContact, error) {
	var contacts []GoogleContact

	input := GetContactsInput{
		Domain:             c.config.Domain,
		GetContactsOptions: GetContactsOptions,
	}
	var feed ContactFeed
	err := c.restClient.DoFull(ctx, input, &feed)
	if err != nil {
		return nil, fmt.Errorf("could not get contacts: %w", err)
	}
	contacts = append(contacts, feed.Entries...)

	// Handle pagination.
	nextPageURL := feed.NextPageURL()
	page := 1
	for nextPageURL != "" {
		page++
		slog.DebugContext(ctx, fmt.Sprintf("Getting Google contacts (page %d): %s", page, nextPageURL))

		var pageFeed ContactFeed
		err := c.restClient.Do(ctx, http.MethodGet, nextPageURL, nil, &pageFeed, restapiclient.OptionHeader("GData-Version", "3.0"))
		if err != nil {
			return nil, fmt.Errorf("could not get contacts (page %d): %w", page, err)
		}
		contacts = append(contacts, pageFeed.Entries...)
		nextPageURL = pageFeed.NextPageURL()
	}
	return contacts, nil
}

type PutContactInput struct {
	EditURL string `api:"httppath"`
	_       string `api:"httpmethod:PUT"`
	_       string `header:"GData-Version:3.0"`
	_       string `header:"Content-Type:application/atom+xml"`
	UseXMLPrefix
	Body GoogleContact `api:"body"`
}

var _ = restapiclient.MustValidateRequestInput[PutContactInput]()

// PutContact updates a contact in the Google Contacts API.
func (c *Client) PutContact(ctx context.Context, contact GoogleContact) error {
	editURL := contact.EditURL()
	if editURL == "" {
		return fmt.Errorf("could not find edit URL for contact %s", contact.ID)
	}

	input := PutContactInput{
		EditURL: editURL,
		Body:    contact,
	}

	err := c.restClient.DoFull(ctx, input, nil)
	if err != nil {
		return fmt.Errorf("could not update contact: %w", err)
	}

	return nil
}
