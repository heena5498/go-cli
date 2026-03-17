# GoCLI

A command-line tool written in Go for interacting with REST APIs.

## Requirements

- Go 1.24+

## Installation

```bash
git clone https://github.com/your-username/GoCLI.git
cd GoCLI
go build -o gocli .
```

## Usage

```bash
./gocli [command] --url <base-url>
```

The `--url` flag is optional and defaults to `https://jsonplaceholder.typicode.com`.

### Commands

#### GET
Fetch a resource from the API.
```bash
./gocli get /posts/1
./gocli get /users
```

#### POST
Create a new resource. Pass the JSON body as the second argument.
```bash
./gocli post /posts '{"title":"Hello","body":"World","userId":1}'
```

#### DELETE
Delete a resource by path.
```bash
./gocli delete /posts/1
```

### Custom Base URL
```bash
./gocli --url http://localhost:8080 get /users
```

## Project Structure

```
GoCLI/
├── main.go           # Entry point
├── api/
│   └── client.go     # HTTP client (GET, POST, DELETE)
├── cmd/
│   ├── root.go       # Root command, flag setup, bootstrapping
│   ├── get.go        # GET subcommand
│   ├── post.go       # POST subcommand
│   └── delete.go     # DELETE subcommand
├── go.mod
└── go.sum
```

## CI/CD

This project uses GitHub Actions to automatically build and test on every push and pull request to `main`.

See [.github/workflows/build.yml](.github/workflows/build.yml).

## Dependencies

- [cobra](https://github.com/spf13/cobra) — CLI framework
