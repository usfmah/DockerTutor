# DockerTutor

**Learn Docker. One command at a time.**

DockerTutor is a terminal-based interactive learning application designed to help beginners learn Docker through structured lessons and hands-on challenges.

Inspired by tools like `vimtutor`, DockerTutor provides a keyboard-driven learning experience directly in your terminal.

## Preview

### Modules Navigation
![DockerTutor Modules](assets/modules.png)

### Lesson View
![DockerTutor Lesson](assets/lesson.png)

## Learning Modules

| Module | Topics |
|---|---|
| 01. Fundamentals | Docker Basics, Working with Images, Running Containers, Container Management |
| 02. Data & Persistence | Docker Volumes |
| 03. Networking | Docker Networking |
| 04. Building & Shipping | Writing Dockerfiles, Docker Compose |

## Tools & Technologies

- **Go** — Core programming language.
- **Bubble Tea** — Terminal UI framework.
- **Lip Gloss** — Terminal styling and layout.
- **Glamour** — Markdown rendering in the terminal.
- **Go Embed** — Embedding lesson content into the application binary.

## Getting Started

### Prerequisites

- Go 1.26 or later.

### Clone the Repository

```bash
git clone https://github.com/usfmah/DockerTutor.git
cd DockerTutor
```

### Run the Application

```bash
go run .
```

### Build

```bash
go build -o DockerTutor .
```

Run the executable:

**Linux:**
```bash
./DockerTutor
```

**Windows:**
```powershell
.\DockerTutor.exe
```

---

**Built with Go, for the terminal.**