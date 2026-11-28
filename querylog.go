package adguard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gmichels/adguard-client-go/models"
)

// Querylog - Get DNS server query log.
func (c *ADG) Querylog(olderThan *string, offset *int, limit *int, search *string, reasons []string) (*models.QueryLog, error) {
	queryParams := url.Values{}

	if olderThan != nil && *olderThan != "" {
		queryParams.Set("older_than", *olderThan)
	}
	if offset != nil && *offset != 0 {
		queryParams.Set("offset", fmt.Sprintf("%d", *offset))
	}
	if limit != nil && *limit != 0 {
		queryParams.Set("limit", fmt.Sprintf("%d", *limit))
	}
	if search != nil && *search != "" {
		queryParams.Set("search", *search)
	}
	for _, reason := range reasons {
		queryParams.Add("reason", reason)
	}

	queryString := queryParams.Encode()
	if queryString != "" {
		queryString = "?" + queryString
	}

	// initialize request
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/control/querylog%s", c.HostURL, queryString), nil)
	if err != nil {
		return nil, err
	}

	// perform request
	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	// convert response to object
	var querylog models.QueryLog
	err = json.Unmarshal(body, &querylog)
	if err != nil {
		return nil, err
	}

	return &querylog, nil
}

// QuerylogClear - Clear the query log
func (c *ADG) QuerylogClear() error {
	// initialize request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/control/querylog_clear", c.HostURL), nil)
	if err != nil {
		return err
	}

	// perform request
	_, err = c.doRequest(req)
	if err != nil {
		return err
	}

	// return nothing
	return nil
}

// QuerylogConfig - Get query log parameters
func (c *ADG) QuerylogConfig() (*models.GetQueryLogConfigResponse, error) {
	// initialize request
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/control/querylog/config", c.HostURL), nil)
	if err != nil {
		return nil, err
	}

	// perform request
	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	// convert response to object
	var queryLogConfig models.GetQueryLogConfigResponse
	err = json.Unmarshal(body, &queryLogConfig)
	if err != nil {
		return nil, err
	}

	// return the object
	return &queryLogConfig, nil
}

// QuerylogConfigUpdate - Set query log parameters
func (c *ADG) QuerylogConfigUpdate(getQueryLogConfigResponse models.GetQueryLogConfigResponse) error {
	// convert provided object to JSON
	rb, err := JSONMarshal(getQueryLogConfigResponse)
	if err != nil {
		return err
	}

	// initialize request
	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/control/querylog/config/update", c.HostURL), strings.NewReader(string(rb)))
	if err != nil {
		return err
	}

	// perform request
	_, err = c.doRequest(req)
	if err != nil {
		return err
	}

	// return nothing
	return nil
}
