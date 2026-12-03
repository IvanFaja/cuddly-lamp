<p align="center">
  <img src="assets/logo.svg" alt="cuddly-lamp logo" width="280" />
</p>

<h1 align="center">⚡ cuddly-lamp</h1>

<p align="center">
  A fast, keyboard-driven CLI and Terminal User Interface (TUI) for running <code>.http</code> request files from your terminal—interactively or in headless mode for automated CI/CD pipelines.
</p>

---

## ✨ Features

* **Interactive Three-Pane TUI**: Browse requests on the left while inspecting formatted response headers and syntax-highlighted JSON bodies on the right.
* **Headless Mode**: Run an entire folder of `.http` files in one command with a clean summary report and proper exit codes (`0` on success, `1` on failure).
* **Dynamic Variables**: Share variables across requests using `config.json`, environment variables, or in-file definitions.
* **Built-in Filtering & Navigation**: Quickly search through large request collections and toggle full keyboard shortcut help anytime with `?`.

## 🚀 Installation

### From Source (Go 1.23+)

```bash
go install github.com/IvanFaja/cuddly-lamp@latest
```

Or clone and build locally:

```bash
git clone https://github.com/IvanFaja/cuddly-lamp.git
cd cuddly-lamp
go build -o cuddly-lamp .
```

## 📖 Quick Start

### 1. Create an `.http` file

Create a file such as `api.http`:

```http
@base_url = https://jsonplaceholder.typicode.com

### Get Post #1
GET {{base_url}}/posts/1
Accept: application/json

### Create a Post
POST {{base_url}}/posts
Content-Type: application/json

{
  "title": "Hello World",
  "body": "Sent from cuddly-lamp",
  "userId": 1
}
```

### 2. Run in Interactive TUI Mode

By default, `cuddly-lamp` scans the current directory recursively for `.http` files:

```bash
cuddly-lamp
```

To point to a specific folder of `.http` files:

```bash
cuddly-lamp -files ./requests
```

### 3. Run in Headless Mode (CI / Automation)

Execute all discovered requests without launching the TUI and print a summary report:

```bash
cuddly-lamp -files ./requests -headless
```

* Exits with status **`0`** when all requests succeed (`2xx`).
* Exits with status **`1`** if any request fails or returns an error status.

## ⚙️ CLI Options

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-files` | `.` | Folder to recursively search for `.http` files |
| `-headless` | `false` | Run all requests without UI and print a summary report |

## 🔧 Configuration & Variables

You can inject variables into your `{{variable_name}}` placeholders from multiple sources. Values are resolved in the following priority order:

1. **`config.json`** in your current working directory
2. **Environment variables** (matched case-insensitively)
3. **In-file variables** (`@variable = value` inside `.http` files)

### Example `config.json`

```json
{
  "base_url": "https://api.example.com",
  "api_token": "your-secret-token"
}
```

### Overriding via Environment Variables

```bash
BASE_URL=https://staging.api.example.com cuddly-lamp -files ./requests -headless
```

## ⌨️ TUI Keyboard Shortcuts

### General & Navigation

| Key | Action |
| :--- | :--- |
| `Tab` | Switch to next pane (`Requests` → `Response Header` → `Response Body`) |
| `Shift+Tab` | Switch to previous pane |
| `Enter` | Execute the selected request (when `Requests` pane is active) |
| `↑` / `k` | Move selection up / scroll viewport up |
| `↓` / `j` | Move selection down / scroll viewport down |
| `?` | Toggle full help menu (shows all commands) |
| `q` / `Ctrl+C` | Quit |

### Request List & Filtering

| Key | Action |
| :--- | :--- |
| `/` | Search / filter requests by title |
| `Enter` | Confirm active filter |
| `Esc` | Clear filter or cancel search |
| `g` / `Home` | Jump to first request |
| `G` / `End` | Jump to last request |
| `←` / `h` / `PgUp` | Previous page |
| `→` / `l` / `PgDn` | Next page |

## 📄 License

MIT