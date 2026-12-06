# Go Notes App

A command-line application written in Go for creating notes and to-do items from the terminal and saving them locally as JSON files. Built as my first Go project to practice language fundamentals, custom packages, and interface composition.

## Features

- Prompts the user via the CLI to create both a **note** (title and content) and a **to-do item**
- Automatically records a creation timestamp (`created_at`) for notes
- Saves notes to lowercase, underscore-separated `.json` files based on the title (e.g., `First go Project` → `first_go_project.json`)
- Saves to-do entries to `todo.json`
- Uses embedded Go interfaces to share display and file-saving workflows across `note` and `todo`
- Validates user input and handles JSON encoding and file I/O errors

## Interface Design

To avoid duplicating display and persistence logic across different data types, `main.go` defines two single-method interfaces and combines them using interface embedding:

```go
type saver interface {
    Save() error
}

type displayer interface {
    Display()
}

type outputabble interface {
    saver
    displayer
}
```

Any type that implements both `Save() error` and `Display()` implicitly satisfies `outputabble`, letting shared logic handle both notes and to-do items cleanly.

## Concepts Practiced

- Go modules and custom packages (`go.mod`, `note`, and `todo`)
- Implicit interfaces and interface embedding (`saver`, `displayer`, `outputabble`)
- Structs, constructor functions, and methods
- Struct tags and JSON serialization (`encoding/json`)
- Timestamps with the `time` package
- Reading multi-word user input from standard input (`bufio`, `os.Stdin`)
- String formatting and file writing (`strings`, `os.WriteFile`)
- Idiomatic Go error handling

## Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) installed (built with **Go 1.27.3**)

### Installation & Usage

1. Clone the repository:

   ```bash
   git clone [https://github.com/BrunoBicalho13/go_notesApp.git](https://github.com/BrunoBicalho13/go_notesApp.git)
   cd go_notesApp
   ```

2. Run the application:

   ```bash
   go run .
   ```

3. Follow the terminal prompts to enter a note and a to-do item:

   ```text
   Note title: First go Project
   Note content: Welcome to my first go project!
   Todo text: Practice Go interfaces
   ```

4. The app displays both entries in the terminal and generates local JSON files in the project directory:

   **`first_go_project.json`**
   ```json
   {"title":"First go Project","content":"Welcome to my first go project!","created_at":"2026-12-05T18:03:00.119552-03:00"}
   ```

   **`todo.json`**
   ```json
   {"text":"Practice Go interfaces"}
   ```

## Project Structure

```text
go_notesApp/
├── note/
│   └── note.go             # Note struct, methods, and JSON persistence
├── todo/
│   └── todo.go             # To-do struct, methods, and JSON persistence
├── first_go_project.json   # Example generated note file
├── todo.json               # Example generated to-do file
├── go.mod                  # Go module definition
├── main.go                 # Entry point, CLI input, and interfaces
└── README.md
```

## Acknowledgments

Built while following **Learn Go ("Golang") from the ground up & in great depth by building multiple demo projects, incl. a REST API** by [Maximilian Schwarzmüller](https://academind.com/).

## Author

**Bruno Bicalho** — [@BrunoBicalho13](https://github.com/BrunoBicalho13)
