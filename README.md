# Go Notes App

A command-line notes application written in Go that takes a title and content from the terminal, timestamps the entry, and saves it locally as a JSON file. Built as my first Go project to practice the fundamentals of the language.

## Features

- Prompts the user for a note title and content via the CLI
- Automatically records a creation timestamp (`created_at`)
- Converts the note title into a lowercase, underscore-separated `.json` filename (e.g., `First go Project` → `first_go_project.json`)
- Serializes the note struct to JSON and writes it to disk
- Validates user input and handles file and encoding errors

## Concepts Practiced

- Go modules and custom packages (`go.mod`, `note` package)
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

3. Enter a title and content when prompted:

   ```text
   Note title: First go Project
   Note content: Welcome to my first go project!
   ```

4. A JSON file named after your title (for example, `first_go_project.json`) is generated in the project directory:

   ```json
   {"title":"First go Project","content":"Welcome to my first go project!","created_at":"2026-12-05T18:03:00.119552-03:00"}
   ```

## Project Structure

```text
go_notesApp/
├── note/
│   └── note.go             # Note struct, methods, and JSON file persistence
├── first_go_project.json   # Example generated note file
├── go.mod                  # Go module definition
├── main.go                 # Application entry point and CLI input handling
└── README.md
```

## Acknowledgments

Built while following **Learn Go ("Golang") from the ground up & in great depth by building multiple demo projects, incl. a REST API** by [Maximilian Schwarzmüller](https://academind.com/).

## Author

**Bruno Bicalho** — [@BrunoBicalho13](https://github.com/BrunoBicalho13)
