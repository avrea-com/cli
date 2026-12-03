package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// DataRecord sends a request to a route that wraps its object as
// {"data": {...}} and returns that object.
func (c *Client) DataRecord(ctx context.Context, method, path string, body any) (map[string]any, error) {
	result, err := c.Do(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	return dataRecord(result)
}

// DataRecordStatus is DataRecord for a write whose success status says what
// it did, such as 201 for an object it created and 200 for one already there.
func (c *Client) DataRecordStatus(ctx context.Context, method, path string, body any) (map[string]any, int, error) {
	result, status, err := c.doStatus(ctx, method, path, body)
	if err != nil {
		return nil, 0, err
	}
	record, err := dataRecord(result)
	return record, status, err
}

func dataRecord(result map[string]any) (map[string]any, error) {
	fields, ok := result["data"].(map[string]any)
	if !ok {
		return nil, errors.New("unexpected API response: expected a data object")
	}
	return decodeRecord(fields)
}

// DataList reads one page of a route that answers {"data": [...],
// "pagination": {...}}.
func (c *Client) DataList(ctx context.Context, path string, query url.Values) (Page, error) {
	body, err := c.Get(ctx, path, query)
	if err != nil {
		return Page{}, err
	}
	return decodePage(body)
}

// StrictDataList is DataList for a listing a command decides from. An answer
// without its rows, or without a next cursor or an explicit final null one,
// is refused: DataList would read either as a complete last page.
func (c *Client) StrictDataList(ctx context.Context, path string, query url.Values) (Page, error) {
	page, err := c.DataList(ctx, path, query)
	switch {
	case err != nil:
		return page, err
	case page.Fields["data"] == nil:
		return page, errors.New("unexpected API response: the listing has no data")
	case !HasPageCursor(page.Fields):
		return page, errors.New("unexpected API response: the listing has no valid pagination cursor")
	}
	return page, nil
}

// PostList sends a read that carries its input in a POST body, such as an
// email address kept out of URLs, and returns the listing it answers.
func (c *Client) PostList(ctx context.Context, path string, body any) (Page, error) {
	result, err := c.Do(ctx, http.MethodPost, path, body)
	if err != nil {
		return Page{}, err
	}
	return decodePage(result)
}
