// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package polymorphism tests the generated client against the generated server, with polymorphic values.
package polymorphism

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/examples/polymorphism/client"
	"github.com/go-swagger/examples/polymorphism/client/operations"
	"github.com/go-swagger/examples/polymorphism/models"
	"github.com/go-swagger/examples/polymorphism/restapi"
	serverops "github.com/go-swagger/examples/polymorphism/restapi/operations"
)

// errNoSensorType is the error for a payload without sensorType, where the factory needs it.
const errNoSensorType = "sensorType in body is required"

func startServer(t *testing.T) *httptest.Server {
	t.Helper()

	doc, err := loads.Analyzed(restapi.SwaggerJSON, "")
	require.NoError(t, err)
	api := restapi.NewServer(serverops.NewFleetAPI(doc))
	api.ConfigureAPI()
	server := httptest.NewServer(api.GetHandler())
	t.Cleanup(server.Close)

	return server
}

func newClient(server *httptest.Server) operations.ClientService {
	transport := httptransport.New(strings.TrimPrefix(server.URL, "http://"), client.DefaultBasePath, []string{"http"})

	return client.New(transport, nil).Operations
}

// post sends raw JSON and returns the status and the body of the response.
func post(t *testing.T, server *httptest.Server, path, body string) (int, string) {
	t.Helper()

	return send(t, server, http.MethodPost, path, body)
}

func send(t *testing.T, server *httptest.Server, method, path, body string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, server.URL+"/api"+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(raw)
}

func truck(id string) *models.Truck {
	t := &models.Truck{PayloadKg: 12000}
	t.SetID(new(id))
	t.SetLabel("Big Blue")
	t.SetWheels(6)

	return t
}

func van(id string) *models.Van {
	v := &models.Van{Seats: 3}
	v.SetID(new(id))
	v.SetWheels(4)

	return v
}

func thermometer(id string) *models.Thermometer {
	th := &models.Thermometer{MinC: -20, MaxC: 50}
	th.SetID(new(id))
	th.SetUnit("C")

	return th
}

func camera(id string) *models.Camera {
	c := &models.Camera{Resolution: "4K"}
	c.SetID(new(id))

	return c
}

func depot(id string) *models.Depot {
	d := &models.Depot{}
	d.SetID(new(id))
	d.City = "Lyon"
	d.DepotAO1P1.DepotAO1P1 = map[string]string{"manager": "Ada"}

	return d
}

// TestLeaves sends a value of each leaf type through the client, and reads it back with its own Go type.
func TestLeaves(t *testing.T) {
	api := newClient(startServer(t))

	for _, asset := range []models.Asset{truck("t1"), van("v1"), thermometer("th1"), camera("c1"), depot("d1")} {
		created, err := api.AddAsset(operations.NewAddAssetParams().WithAsset(asset))
		require.NoError(t, err)
		assert.IsType(t, asset, created.Payload)

		got, err := api.GetAsset(operations.NewGetAssetParams().WithID(*asset.ID()))
		require.NoError(t, err)
		assert.Equal(t, asset, got.Payload)
	}

	list, err := api.ListAssets(operations.NewListAssetsParams())
	require.NoError(t, err)
	require.Len(t, list.Payload, 5)
	assert.Equal(t, "Truck", list.Payload[0].Kind())
	assert.Equal(t, "van", list.Payload[1].Kind())

	sensors, err := api.ListSensors(operations.NewListSensorsParams())
	require.NoError(t, err)
	require.Len(t, sensors.Payload, 2)
	assert.IsType(t, &models.Thermometer{}, sensors.Payload[0])
	assert.Equal(t, "Thermometer", sensors.Payload[0].SensorType())
	assert.IsType(t, &models.Camera{}, sensors.Payload[1])

	depotBack, ok := list.Payload[4].(*models.Depot)
	require.True(t, ok)
	assert.Equal(t, map[string]string{"manager": "Ada"}, depotBack.DepotAO1P1.DepotAO1P1)
}

// TestWire checks the JSON on the wire.
func TestWire(t *testing.T) {
	server := startServer(t)

	for _, tc := range []struct {
		name string
		body string
		want []string
	}{
		{
			name: "a truck writes its kind and the JSON name of Label",
			body: `{"kind":"Truck","id":"t1","name":"Big Blue","wheels":6,"payloadKg":12000}`,
			want: []string{`"kind":"Truck"`, `"name":"Big Blue"`, `"wheels":6`, `"payloadKg":12000`},
		},
		{
			name: "a van takes its x-discriminator-value",
			body: `{"kind":"van","id":"v1","wheels":4}`,
			want: []string{`"kind":"van"`},
		},
		{
			name: "a sensor carries both discriminators",
			body: `{"kind":"Camera","sensorType":"Camera","id":"c1","resolution":"4K"}`,
			want: []string{`"kind":"Camera"`, `"sensorType":"Camera"`},
		},
		{
			name: "a depot keeps the keys it does not declare",
			body: `{"kind":"Depot","id":"d1","city":"Lyon","manager":"Ada"}`,
			want: []string{`"manager":"Ada"`, `"city":"Lyon"`},
		},
		{
			name: "a vehicle that is no truck nor van",
			body: `{"kind":"Vehicle","id":"x1","wheels":2}`,
			want: []string{`"kind":"Vehicle"`, `"wheels":2`},
		},
		{
			name: "an asset that is nothing more",
			body: `{"kind":"Asset","id":"a1"}`,
			want: []string{`"kind":"Asset"`, `"id":"a1"`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := post(t, server, "/assets", tc.body)
			require.Equal(t, http.StatusCreated, status, body)
			for _, want := range tc.want {
				assert.Contains(t, body, want)
			}
		})
	}
}

// TestRejects checks the values that no type of the hierarchy accepts.
func TestRejects(t *testing.T) {
	server := startServer(t)

	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"unknown kind", `{"kind":"Boat","id":"b1"}`, `invalid kind value: \"Boat\"`},
		{"kind is case-sensitive", `{"kind":"Van","id":"v1"}`, `invalid kind value: \"Van\"`},
		{"missing kind", `{"id":"x1"}`, `kind in body is required`},
		{"missing sensorType", `{"kind":"Camera","id":"c1"}`, errNoSensorType},
		{"discriminators disagree", `{"kind":"Camera","sensorType":"Thermometer","id":"c1"}`, `invalid`},
		{"a subtype validates its own fields", `{"kind":"Truck","id":"t1","wheels":1}`, `wheels`},
		{"a base field is validated too", `{"kind":"Truck","id":""}`, `id`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := post(t, server, "/assets", tc.body)
			assert.Equal(t, http.StatusUnprocessableEntity, status, body)
			assert.Contains(t, body, tc.want)
		})
	}
}

// TestYard sends an object that holds assets in every position: a property, a map, a map of arrays and an array of
// arrays.
func TestYard(t *testing.T) {
	api := newClient(startServer(t))

	yard := &models.Yard{
		Name:   new("north"),
		Assets: map[string]models.Asset{"gate": camera("c1"), "dock": van("v1")},
		Zones:  map[string][]models.Asset{"cold": {thermometer("th1"), depot("d1")}},
		Rows:   [][]models.Asset{{truck("t1"), van("v2")}, {camera("c2")}},
		Escort: truck("t2"),
	}
	yard.SetFlagship(truck("t3"))

	_, err := api.PutYard(operations.NewPutYardParams().WithName("north").WithYard(yard))
	require.NoError(t, err)

	got, err := api.GetYard(operations.NewGetYardParams().WithName("north"))
	require.NoError(t, err)
	assert.Equal(t, yard, got.Payload)

	assert.IsType(t, &models.Truck{}, got.Payload.Flagship())
	assert.IsType(t, &models.Camera{}, got.Payload.Assets["gate"])
	assert.IsType(t, &models.Depot{}, got.Payload.Zones["cold"][1])
	assert.IsType(t, &models.Van{}, got.Payload.Rows[0][1])

	raw, err := json.Marshal(got.Payload)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"flagship":{`)
}

// TestFactories reads JSON with the factories of the base type and of the two intermediate types.
func TestFactories(t *testing.T) {
	consumer := runtime.JSONConsumer()

	for _, tc := range []struct {
		name    string
		json    string
		asset   string // Go type from UnmarshalAsset
		vehicle string // Go type from UnmarshalVehicle, or the error
		sensor  string // Go type from UnmarshalSensor, or the error: it reads sensorType first
	}{
		{
			name:    "truck",
			json:    `{"kind":"Truck","id":"t1","wheels":6}`,
			asset:   "*models.Truck",
			vehicle: "*models.Truck",
			sensor:  errNoSensorType,
		},
		{
			name:    "vehicle",
			json:    `{"kind":"Vehicle","id":"x1","wheels":2}`,
			asset:   "*models.vehicle",
			vehicle: "*models.vehicle",
			sensor:  errNoSensorType,
		},
		{
			name:    "camera",
			json:    `{"kind":"Camera","sensorType":"Camera","id":"c1"}`,
			asset:   "*models.Camera",
			vehicle: `invalid kind value: "Camera"`,
			sensor:  "*models.Camera",
		},
		{
			name:    "asset",
			json:    `{"kind":"Asset","id":"a1"}`,
			asset:   "*models.asset",
			vehicle: `invalid kind value: "Asset"`,
			sensor:  errNoSensorType,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asset, err := models.UnmarshalAsset(strings.NewReader(tc.json), consumer)
			require.NoError(t, err)
			assert.Equal(t, tc.asset, fmt.Sprintf("%T", asset))

			vehicle, err := models.UnmarshalVehicle(strings.NewReader(tc.json), consumer)
			assert.Equal(t, tc.vehicle, typeOrError(vehicle, err))

			sensor, err := models.UnmarshalSensor(strings.NewReader(tc.json), consumer)
			assert.Equal(t, tc.sensor, typeOrError(sensor, err))
		})
	}
}

func typeOrError(value any, err error) string {
	if err != nil {
		return err.Error()
	}

	return fmt.Sprintf("%T", value)
}
