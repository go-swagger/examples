// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"net/http"
	"strings"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/runtime/server-middleware/etag"

	"github.com/go-swagger/examples/etag-revalidation/models"
	"github.com/go-swagger/examples/etag-revalidation/restapi/operations"
	"github.com/go-swagger/examples/etag-revalidation/store"
)

//go:generate swagger generate server --target ../../etag-revalidation --name Catalog --spec ../swagger.yml --principal any

func configureFlags(api *operations.CatalogAPI) {
	// api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{ ... }
	_ = api
}

func configureAPI(api *operations.CatalogAPI) http.Handler {
	// configure the api here
	api.ServeError = errors.ServeError

	// Set your custom logger if needed. Default one is log.Printf
	// Expected interface func(string, ...any)
	//
	// Example:
	// api.Logger = log.Printf

	api.UseSwaggerUI()
	// To continue using redoc as your UI, uncomment the following line
	// api.UseRedoc()

	// The spec is served at /swagger.json and the UI at {basePath}/docs.
	// To serve the spec at another path (e.g. under the base path), uncomment the following lines.
	// api.Middleware replaces the handler built by api.Serve: UseSwaggerUI and UseRedoc no longer
	// apply, so pick the UI here. Use api.Context().APIHandler for ReDoc.
	//
	// api.Middleware = func(builder middleware.Builder) http.Handler {
	//   return api.Context().APIHandlerSwaggerUI(builder, middleware.WithUISpecURL("/v1/swagger.json"))
	// }

	api.JSONConsumer = runtime.JSONConsumer()

	api.JSONProducer = runtime.JSONProducer()

	products := store.New()

	// snippet:getProduct
	// The handler compares If-None-Match with the current ETag, and answers 304 without a body when they match.
	api.GetProductHandler = operations.GetProductHandlerFunc(func(params operations.GetProductParams) middleware.Responder {
		product, current, ok := products.Get(params.ID)
		if !ok {
			return notFound(params.ID)
		}

		if params.IfNoneMatch != nil && etag.Match(*params.IfNoneMatch, current) {
			return operations.NewGetProductNotModified().WithETag(current)
		}

		return operations.NewGetProductOK().WithETag(current).WithPayload(&product)
	})
	// endsnippet:getProduct

	// snippet:getLegacyProduct
	// The legacy handler ignores If-None-Match, and sends its ETag without the quotes required by RFC 9110.
	api.GetLegacyProductHandler = operations.GetLegacyProductHandlerFunc(func(params operations.GetLegacyProductParams) middleware.Responder {
		product, current, ok := products.Get(params.ID)
		if !ok {
			return operations.NewGetLegacyProductNotFound().WithPayload(&models.Error{Message: new("no product " + params.ID)})
		}

		return operations.NewGetLegacyProductOK().WithETag(strings.Trim(current, `"`)).WithPayload(&product)
	})
	// endsnippet:getLegacyProduct

	api.UpdateProductHandler = operations.UpdateProductHandlerFunc(func(params operations.UpdateProductParams) middleware.Responder {
		product, current, ok := products.Update(params.ID, *params.Product)
		if !ok {
			return operations.NewUpdateProductNotFound().WithPayload(&models.Error{Message: new("no product " + params.ID)})
		}

		return operations.NewUpdateProductOK().WithETag(current).WithPayload(&product)
	})

	api.PreServerShutdown = func() {}

	api.ServerShutdown = func() {}

	return setupGlobalMiddleware(api.Serve(setupMiddlewares))
}

// The TLS configuration before HTTPS server starts.
func configureTLS(tlsConfig *tls.Config) {
	// Make all necessary changes to the TLS configuration here.
	_ = tlsConfig
}

// As soon as server is initialized but not run yet, this function will be called.
// If you need to modify a config, store server instance to stop it individually later, this is the place.
// This function can be called multiple times, depending on the number of serving schemes.
// scheme value will be set accordingly: "http", "https" or "unix".
func configureServer(server *http.Server, scheme, addr string) {
	_ = server
	_ = scheme
	_ = addr
}

// The middleware configuration is for the handler executors. These do not apply to the swagger.json document.
// The middleware executes after routing but before authentication, binding and validation.
func setupMiddlewares(handler http.Handler) http.Handler {
	return handler
}

// The middleware configuration happens before anything, this middleware also applies to serving the swagger.json document.
// So this is a good place to plug in a panic handling middleware, logging and metrics.
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	// The server serves the spec it routes on (embedded from swagger.json) at /swagger.json.
	// To serve another document there, e.g. a spec written for your users, uncomment the following line.
	// docui is "github.com/go-openapi/runtime/server-middleware/docui"; mySpec is the JSON document, as []byte.
	//
	// handler = docui.ServeSpec(mySpec, handler)

	return handler
}

func notFound(id string) middleware.Responder {
	return operations.NewGetProductNotFound().WithPayload(&models.Error{Message: new("no product " + id)})
}
