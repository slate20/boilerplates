# Go Web App Boilerplate

## Overview

This project is a lightweight and ready-to-use boilerplate for building web applications in Go. It comes pre-configured with a set of sensible defaults and essential features to get you started quickly.

### What's Included?

*   **Web Framework:** Uses `gorilla/mux` for routing, providing flexibility in handling HTTP requests.
*   **Database:** Integrated with `GORM`, an ORM for Go, and is set up to use a `SQLite` database out of the box. Can be modified to use others DB's of your choice.
*   **Frontend Interactivity:** Includes [HTMX](https://htmx.org/) to allow for modern, dynamic user interfaces with minimal or no JavaScript.
*   **Live Reloading:** Development is streamlined with `Air`, which automatically rebuilds and restarts the application whenever you make changes to the code.
*   **Templating:** Utilizes Go's standard `html/template` engine for rendering dynamic HTML pages.
*   **Static Files:** Serves static assets like CSS and images from the `web/static` directory.
*   **Configuration:** Manages environment variables for application settings (e.g., port, database URL) via a `.env` file.
*   **Structured Layout:** The code is organized into a clean and maintainable structure, separating concerns like database logic, request handlers, and application configuration.

## Prerequisites

- [Go](https://golang.org/doc/install) (version 1.24.3 or later)
- [Air](https://github.com/air-verse/air) for live reloading

## Getting Started

1. **Clone the repository:**
   ```bash
   git clone --branch go-webapp https://github.com/slate20/boilerplates.git
   mv boilerplates <insert-desired-directory-name>
   cd <your-directory-name>
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Run the application:**
   ```bash
   air
   ```
   The application will be running at [http://localhost:8080](http://localhost:8080).

## Project Structure

- `cmd/`: Main application code.
  - `main.go`: Application entry point.
  - `config.go`: Environment variable loading.
  - `server.go`: Server setup.
- `internal/`: Internal application logic.
  - `database/`: Database setup.
  - `models/`: Data models.
  - `handlers/`: HTTP request handlers.
  - `templates/`: Template loading.
- `web/`: Frontend files.
  - `static/`: Static assets (CSS, JavaScript, images).
  - `templates/`: HTML templates.
- `.air.toml`: Configuration for Air (live reloading).
- `go.mod`, `go.sum`: Go module files.
- `Makefile`: (Optional) For build automation.

## Changing the Application Name

To change the name of the application, you'll need to update the Go module path and then update all the import paths in the source code.

1.  **Update the module path in `go.mod`:**

    Open the `go.mod` file and change the module name from `go-webapp` to your new application name. For example:

    ```
    module your-new-app-name
    ```

2.  **Update import paths:**

    You'll need to search for all occurrences of `go-webapp/` in your `*.go` files and replace them with `your-new-app-name/`. You can use the following command to do this on Linux/macOS:

    ```bash
    find . -type f -name '*.go' -exec sed -i 's|go-webapp/|your-new-app-name/|g' {} +
    ```

3.  **Tidy up the dependencies:**

    Finally, run `go mod tidy` to ensure all your dependencies are in order.

    ```bash
    go mod tidy
    ```

## Key Technologies

- **Backend:** Go
- **Routing:** `gorilla/mux`
- **Database:** GORM with SQLite
- **Live Reload:** Air
