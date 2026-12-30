// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package customformats tests the generated client against the generated server.
package customformats

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/examples/custom-formats/client"
	"github.com/go-swagger/examples/custom-formats/client/operations"
	"github.com/go-swagger/examples/custom-formats/models"
	"github.com/go-swagger/examples/custom-formats/restapi"
	serverops "github.com/go-swagger/examples/custom-formats/restapi/operations"
	"github.com/go-swagger/examples/custom-formats/shop"
)

func startServer(t *testing.T) *httptest.Server {
	t.Helper()

	doc, err := loads.Analyzed(restapi.SwaggerJSON, "")
	require.NoError(t, err)
	api := restapi.NewServer(serverops.NewShopAPI(doc))
	api.ConfigureAPI()
	server := httptest.NewServer(api.GetHandler())
	t.Cleanup(server.Close)

	return server
}

// article builds an article. The Go types of the formats are the ones of the package shop.
func article(t *testing.T, sku shop.SKU, name, price string) *models.Article {
	t.Helper()

	parsed, err := shop.ParsePrice(price)
	require.NoError(t, err)

	return &models.Article{Sku: &sku, Name: &name, Price: &parsed}
}

func TestClient(t *testing.T) {
	server := startServer(t)
	transport := httptransport.New(strings.TrimPrefix(server.URL, "http://"), client.DefaultBasePath, []string{"http"})
	api := client.New(transport, nil).Operations

	for _, item := range []*models.Article{
		article(t, "TEA-0042", "Sencha", "12.50"),
		article(t, "POT-0007", "Teapot", "149.90"),
	} {
		_, err := api.AddArticle(operations.NewAddArticleParams().WithArticle(item))
		require.NoError(t, err)
	}

	t.Run("get an article by SKU", func(t *testing.T) {
		got, err := api.GetArticle(operations.NewGetArticleParams().WithSku("TEA-0042"))
		require.NoError(t, err)
		assert.Equal(t, "12.50", got.Payload.Price.String())

		_, err = api.GetArticle(operations.NewGetArticleParams().WithSku("TEA-0001"))
		var notFound *operations.GetArticleNotFound
		require.ErrorAs(t, err, &notFound)
	})

	t.Run("list the articles up to a price", func(t *testing.T) {
		// the default of maxPrice is 100.00
		got, err := api.ListArticles(operations.NewListArticlesParams())
		require.NoError(t, err)
		require.Len(t, got.Payload, 1)
		assert.Equal(t, shop.SKU("TEA-0042"), *got.Payload[0].Sku)

		limit, err := shop.ParsePrice("149.90")
		require.NoError(t, err)
		got, err = api.ListArticles(operations.NewListArticlesParams().WithMaxPrice(&limit))
		require.NoError(t, err)
		assert.Len(t, got.Payload, 2)
	})
}

// TestInvalidValues sends values that the Go types can't hold, which the generated client can't do.
func TestInvalidValues(t *testing.T) {
	const articles = "/articles"
	server := startServer(t)

	send := func(t *testing.T, method, path, body string) (int, string) {
		t.Helper()

		req, err := http.NewRequestWithContext(t.Context(), method, server.URL+client.DefaultBasePath+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		content, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		return resp.StatusCode, string(content)
	}

	for name, tc := range map[string]struct {
		method, path, body string
		status             int
		want               string
	}{
		"valid":                  {http.MethodPost, articles, `{"sku":"TEA-0042","name":"Sencha","price":12.5}`, http.StatusCreated, `"price":12.50`},
		"invalid SKU, body":      {http.MethodPost, articles, `{"sku":"TEA-42","name":"Sencha","price":12.5}`, http.StatusBadRequest, "a SKU looks like TEA-0042"},
		"too many decimals":      {http.MethodPost, articles, `{"sku":"TEA-0042","name":"Sencha","price":12.505}`, http.StatusBadRequest, "2 decimals at most"},
		"price below minimum":    {http.MethodPost, articles, `{"sku":"TEA-0042","name":"Sencha","price":0}`, http.StatusUnprocessableEntity, "greater than or equal to 0.01"},
		"invalid SKU, path":      {http.MethodGet, "/articles/tea", "", http.StatusUnprocessableEntity, "sku"},
		"invalid price in query": {http.MethodGet, "/articles?maxPrice=1.999", "", http.StatusUnprocessableEntity, "maxPrice"},
	} {
		t.Run(name, func(t *testing.T) {
			status, body := send(t, tc.method, tc.path, tc.body)
			assert.Equal(t, tc.status, status, body)
			assert.Contains(t, body, tc.want)
		})
	}
}
