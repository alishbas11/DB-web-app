# Go Notes Web Application

A lightweight, full-stack local **Notes Web Application** built with **Go**, **SQLite**, and styled **HTML/CSS**. Originally adapted from a GoLand tutorial to run smoothly inside **Visual Studio Code** on Windows, this app lets you create, view, and delete notes through a clean browser interface backed by a persistent local database (`notes.db`).

---

## Features

- **Create Notes:** Submit notes with a title and body via a web form (`POST /add`).
- **View Notes:** Automatically displays all saved notes as clean cards (`GET /`), with an empty-state message when none exist.
- **Delete Notes:** Remove any note by its ID with a single click (`POST /delete`).
- **Persistent Storage:** All data is saved locally in `./notes.db` using SQLite.
- **Styled Frontend:** Responsive, card-based UI with custom CSS directly inside `index.html`.
- **Safe Queries & Rendering:** Uses parameterized SQL queries (`?`) to prevent basic SQL injection and Go's `html/template` to escape output against XSS.

---

## Screenshots


### Main Interface & Add Note Form
![Notes App Home](screenshots/1.png)
### Notes list
![Notes list](screenshots/2.png)

---

## Project Structure

```text
notes-app/
├── database.go     # SQLite connection and table initialization
├── note.go         # Note struct and CRUD database operations
├── main.go         # HTTP server, routing (/, /add, /delete), and handlers
├── index.html      # Styled HTML template with Go template tags
├── go.mod          # Go module definition and dependencies
├── notes.db        # Auto-generated SQLite database file (created on run)
└── README.md       # Project documentation
```

---

## Prerequisites

Before running this project on **Windows** with **VS Code**, make sure you have:

1. **Go (1.16 or higher):** Download from [go.dev](https://go.dev/dl/) and verify with:
   ```powershell
   go version
   ```
2. **Visual Studio Code:** With the official **Go** extension (`golang.go`) installed.
3. **A C Compiler (GCC for `cgo`):** Required by `github.com/mattn/go-sqlite3`. On Windows, install **MSYS2** (`ucrt64` toolchain) or **TDM-GCC** and add its `bin` folder (e.g., `C:\msys64\ucrt64\bin`) to your System `PATH`.
   ```powershell
   gcc --version
   ```

---

## How to Run the Project

1. **Clone or create the project folder** and open it in VS Code:
   ```powershell
   cd notes-app
   ```

2. **Initialize the Go module and download the SQLite driver** (if setting up from scratch):
   ```powershell
   go mod init notes-app
   go get github.com/mattn/go-sqlite3
   ```

3. **Verify Go environment settings** (important on Windows with MSYS2 `ucrt64`):
   ```powershell
   go env -w CGO_ENABLED=1
   go env -w GOARCH=amd64
   go env -w CC=C:\msys64\ucrt64\bin\gcc.exe
   ```

4. **Start the server** from the VS Code integrated terminal:
   ```powershell
   go run .
   ```
   You should see:
   ```text
   Server started at :8080
   ```

5. **Open the app in your browser:**
   Navigate to [http://localhost:8080](http://localhost:8080).

> **Tip:** Press `Ctrl + C` in the terminal to stop the server cleanly.




## License
This project is open for personal learning and portfolio use. Adapted from the official [JetBrains GoLand Notes App Tutorial](https://www.jetbrains.com/help/go/building-the-notes-app-with-a-database-and-a-web-form.html#0).