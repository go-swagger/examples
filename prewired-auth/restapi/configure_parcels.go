// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"log"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/examples/prewired-auth/auth"
	"github.com/go-swagger/examples/prewired-auth/models"
	"github.com/go-swagger/examples/prewired-auth/restapi/operations"
	"github.com/go-swagger/examples/prewired-auth/store"
)

//go:generate swagger generate server --target ../../prewired-auth --name Parcels --spec ../swagger.yml --principal models.Principal --with-auth

// issuer grants the tokens of the partner applications, and checks them.
var issuer = auth.NewIssuer()

// sessions has the customers who logged in.
var sessions = auth.NewSessions()

func configureFlags(api *operations.ParcelsAPI) {
	// api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{ ... }
	_ = api
}

func configureAPI(api *operations.ParcelsAPI) http.Handler {
	// configure the api here
	api.ServeError = errors.ServeError

	// Set your custom logger if needed. Default one is log.Printf
	// Expected interface func(string, ...any)
	api.Logger = log.Printf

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

	// snippet:wiring
	// Authentication has a function for each security scheme of the spec.
	configureAuth(api, Authentication{
		Carrier:     security.StaticSubjects(auth.Carriers()),
		Customer:    auth.CheckCustomer,
		PartnerApp:  issuer.CheckToken,
		PartnerKey:  security.StaticKeys(auth.PartnerKeys()),
		Session:     sessions.Check,
		TrackingKey: security.StaticKeys(auth.TrackingKeys()),
	})
	// endsnippet:wiring

	// Set your custom authorizer if needed. Default one is security.Authorized()
	// Expected interface runtime.Authorizer
	//
	// Example:
	// api.APIAuthorizer = security.Authorized()

	parcels := store.New()

	api.GetStatusHandler = operations.GetStatusHandlerFunc(func(_ operations.GetStatusParams) middleware.Responder {
		return operations.NewGetStatusOK().WithPayload(&models.Status{Status: "up"})
	})
	// snippet:login
	// The basic scheme has checked the password before the handler runs.
	api.LoginHandler = operations.LoginHandlerFunc(func(_ operations.LoginParams, principal *models.Principal) middleware.Responder {
		return operations.NewLoginNoContent().WithSetCookie(sessions.Open(principal).String())
	})
	// endsnippet:login
	api.ListParcelsHandler = operations.ListParcelsHandlerFunc(func(_ operations.ListParcelsParams, principal *models.Principal) middleware.Responder {
		api.Logger("list parcels for %s (%s)", principal.Name, principal.Kind)

		return operations.NewListParcelsOK().WithPayload(parcels.List())
	})
	api.SendParcelHandler = operations.SendParcelHandlerFunc(func(params operations.SendParcelParams, principal *models.Principal) middleware.Responder {
		// The request has two credentials, the token and the key, and the handler gets the principal of one of them. In this
		// example, they both give the name of the partner.
		return operations.NewSendParcelCreated().WithPayload(parcels.Add(*params.Parcel.Recipient, principal.Name))
	})
	api.MoveParcelHandler = operations.MoveParcelHandlerFunc(func(params operations.MoveParcelParams, principal *models.Principal) middleware.Responder {
		api.Logger("%s (%s) moves %s", principal.Name, principal.Kind, params.ID)
		parcel := parcels.Move(params.ID, *params.Move.Location)
		if parcel == nil {
			return operations.NewMoveParcelDefault(http.StatusNotFound).
				WithPayload(&models.Error{Code: http.StatusNotFound, Message: new("no parcel " + params.ID)})
		}

		return operations.NewMoveParcelOK().WithPayload(parcel)
	})
	// snippet:optional
	api.TrackParcelHandler = operations.TrackParcelHandlerFunc(func(params operations.TrackParcelParams, principal *models.Principal) middleware.Responder {
		parcel := parcels.Get(params.ID)
		if parcel == nil {
			return operations.NewTrackParcelDefault(http.StatusNotFound).
				WithPayload(&models.Error{Code: http.StatusNotFound, Message: new("no parcel " + params.ID)})
		}
		if principal == nil { // no tracking key
			parcel = &models.Parcel{ID: parcel.ID, Location: parcel.Location, Recipient: new("hidden")}
		}

		return operations.NewTrackParcelOK().WithPayload(parcel)
	})
	// endsnippet:optional

	api.PreServerShutdown = func() {}

	api.ServerShutdown = func() {}

	return setupGlobalMiddleware(api.Serve(setupMiddlewares))
}

// snippet:tls

// The TLS configuration before HTTPS server starts.
func configureTLS(tlsConfig *tls.Config) {
	if tlsConfig.ClientCAs == nil {
		// Without --tls-ca, do not ask for a certificate: Go would accept one signed by any public authority.
		return
	}

	// With --tls-ca, the server refuses the connection of a client without a certificate. Here, only the carriers have one:
	// verify it if there is one, and let the security requirements of each operation do the rest.
	tlsConfig.ClientAuth = tls.VerifyClientCertIfGiven
}

// endsnippet:tls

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
	// The token endpoint is not part of the API. Usually, another server provides it.
	mux := http.NewServeMux()
	mux.Handle("/oauth/token", issuer)
	mux.Handle("/", handler)

	return mux
}
