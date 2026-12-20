---
title: "Petstore API"
params:
  kind: "api"
---

A pet store, to show how `swagger generate markdown site` renders an API.

Every request needs a credential: see [Authentication](#authentication).

> [Find out more about Swagger](https://swagger.io)

## Contents

* [Operations](operations/_index.md)
  * [pet](operations/pet/_index.md)
  * [store](operations/store/_index.md)
* [Models](models/_index.md)

## About this API

* Version: 1.0.0

## Base URL

* `https://petstore.example.com/api/v2`

## Media types

| Request | Response |
|---|---|
| `application/json` | `application/json` |

## Authentication

### keys

* Type: apikey, in header `X-Auth-Roles`

### roles

* Type: oauth2
* Flow: accessCode
* Authorization URL: https://accounts.google.com/o/oauth2/v2/auth
* Token URL: https://www.googleapis.com/oauth2/v4/token

| Scope | Description |
|---|---|
| `admin` | Platform admin |
| `member` | Platform member |
