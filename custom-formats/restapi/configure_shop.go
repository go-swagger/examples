// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/examples/custom-formats/models"
	"github.com/go-swagger/examples/custom-formats/restapi/operations"
	"github.com/go-swagger/examples/custom-formats/store"
)

// snippet:generate
//go:generate swagger build --with ../shop --output ../bin/swagger-shop
//go:generate ../bin/swagger-shop generate server --target ../../custom-formats --name Shop --spec ../swagger.yml
// endsnippet:generate

func configureFlags(api *operations.ShopAPI) {
	// api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{ ... }
	_ = api
}

func configureAPI(api *operations.ShopAPI) http.Handler {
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

	articles := store.New()

	api.AddArticleHandler = operations.AddArticleHandlerFunc(func(params operations.AddArticleParams) middleware.Responder {
		articles.Put(params.Article)

		return operations.NewAddArticleCreated().WithPayload(params.Article)
	})
	// snippet:handlers
	api.GetArticleHandler = operations.GetArticleHandlerFunc(func(params operations.GetArticleParams) middleware.Responder {
		article, ok := articles.Get(params.Sku) // params.Sku is a shop.SKU
		if !ok {
			message := "no article " + params.Sku.String()

			return operations.NewGetArticleNotFound().WithPayload(&models.Error{Code: http.StatusNotFound, Message: &message})
		}

		return operations.NewGetArticleOK().WithPayload(article)
	})
	api.ListArticlesHandler = operations.ListArticlesHandlerFunc(func(params operations.ListArticlesParams) middleware.Responder {
		// params.MaxPrice is a *shop.Price, with the default of the spec
		return operations.NewListArticlesOK().WithPayload(articles.UpTo(*params.MaxPrice))
	})
	// endsnippet:handlers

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
