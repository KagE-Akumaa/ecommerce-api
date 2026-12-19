# Ecommerce API

A Go HTTP API for a product catalog. List products, look up a product by ID, or add a product using JSON. The server starts with a mechanical keyboard and a gaming mouse in its in-memory catalog. Products added through the API are cleared when the server restarts.

## Quick start

Install Go 1.27.4 or later, as specified in [`go.mod`](go.mod). Run the server from the repository root.

```sh
go run ./cmd/api
```

The server listens on port `8000` by default. In another terminal, check that it is running.

```sh
curl http://localhost:8000/health
```

```json
{"status":"ok"}
```

Set `PORT` in your environment to use a different port, for example `PORT=8080 go run ./cmd/api`. The server also loads an optional `.env` file from the working directory. The catalog runs without a database or any required environment variables.

## API endpoints

| Method | Path | Success response |
| --- | --- | --- |
| `GET` | `/health` | `200 OK` with the server status |
| `GET` | `/products` | `200 OK` with an array of products in unspecified order |
| `GET` | `/products/{id}` | `200 OK` with the requested product |
| `POST` | `/products` | `201 Created` with the new product and its assigned ID |

### List and retrieve products

```sh
curl http://localhost:8000/products
curl http://localhost:8000/products/1
```

Product IDs are positive integers. A malformed or nonpositive ID returns `400 Bad Request`. A valid ID that is missing from the catalog returns `404 Not Found`.

### Create a product

```sh
curl -i -X POST http://localhost:8000/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"USB-C Cable","description":"Two-meter cable","price":49900,"stock":25}'
```

| Field | Accepted value |
| --- | --- |
| `name` | Required string with at least one non-whitespace character |
| `description` | Optional string |
| `price` | Required positive integer |
| `stock` | Nonnegative integer that defaults to `0` when omitted |

Send a single JSON object up to 1 MiB. An invalid body, an unknown field, or a field that fails validation returns `400 Bad Request`.

## Development

| Path | Purpose |
| --- | --- |
| [`cmd/api`](cmd/api) | Application entry point |
| [`internal/config`](internal/config) | Environment configuration |
| [`internal/server`](internal/server) | HTTP server, health endpoint, and sample products |
| [`internal/product`](internal/product) | Product model, handlers, and in-memory repository |
| [`internal/api`](internal/api) | Shared JSON request and response helpers |

Use `go test ./...` to check all packages. Build a local executable with `go build -o bin/api ./cmd/api`.

## License

This project is distributed under the [MIT License](LICENSE).
