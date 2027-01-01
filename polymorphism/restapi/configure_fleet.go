// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/examples/polymorphism/models"
	"github.com/go-swagger/examples/polymorphism/restapi/operations"
	"github.com/go-swagger/examples/polymorphism/store"
)

//go:generate swagger generate server --target ../../polymorphism --name Fleet --spec ../swagger.yml --principal any

func configureFlags(api *operations.FleetAPI) {
	// api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{ ... }
	_ = api
}

func configureAPI(api *operations.FleetAPI) http.Handler {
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

	db := store.New()

	api.AddAssetHandler = operations.AddAssetHandlerFunc(func(params operations.AddAssetParams) middleware.Responder {
		if err := db.AddAsset(params.Asset); err != nil {
			return operations.NewAddAssetConflict().WithPayload(&models.Error{Message: new(err.Error())})
		}

		return operations.NewAddAssetCreated().WithPayload(params.Asset)
	})
	api.GetAssetHandler = operations.GetAssetHandlerFunc(func(params operations.GetAssetParams) middleware.Responder {
		asset, ok := db.Asset(params.ID)
		if !ok {
			return operations.NewGetAssetNotFound().WithPayload(&models.Error{Message: new("no asset " + params.ID)})
		}

		return operations.NewGetAssetOK().WithPayload(asset)
	})
	api.ListAssetsHandler = operations.ListAssetsHandlerFunc(func(_ operations.ListAssetsParams) middleware.Responder {
		return operations.NewListAssetsOK().WithPayload(db.Assets())
	})
	api.ListSensorsHandler = operations.ListSensorsHandlerFunc(func(_ operations.ListSensorsParams) middleware.Responder {
		return operations.NewListSensorsOK().WithPayload(db.Sensors())
	})
	api.GetYardHandler = operations.GetYardHandlerFunc(func(params operations.GetYardParams) middleware.Responder {
		yard, ok := db.Yard(params.Name)
		if !ok {
			return operations.NewGetYardNotFound().WithPayload(&models.Error{Message: new("no yard " + params.Name)})
		}

		return operations.NewGetYardOK().WithPayload(yard)
	})
	api.PutYardHandler = operations.PutYardHandlerFunc(func(params operations.PutYardParams) middleware.Responder {
		db.PutYard(params.Yard)

		return operations.NewPutYardOK().WithPayload(params.Yard)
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
