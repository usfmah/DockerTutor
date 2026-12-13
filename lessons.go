package main

type Lesson struct {
    ID    string
    Title string
    File  string
}

type Module struct {
    ID      string
    Title   string
    Lessons []Lesson
}

var modules = []Module{
    {
        ID:    "fundamentals",
        Title: "Docker Fundamentals",
        Lessons: []Lesson{
            {
                ID:    "docker-basics",
                Title: "Docker Basics",
                File:  "content/fundamentals/01-docker-basics.md",
            },
            {
                ID:    "working-with-images",
                Title: "Working with Images",
                File:  "content/fundamentals/02-working-with-images.md",
            },
            {
                ID:    "running-containers",
                Title: "Running Containers",
                File:  "content/fundamentals/03-running-containers.md",
            },
            {
                ID:    "container-management",
                Title: "Container Management",
                File:  "content/fundamentals/04-container-management.md",
            },
        },
    },
    {
        ID:    "data-persistence",
        Title: "Data & Persistence",
        Lessons: []Lesson{
            {
                ID:    "docker-volumes",
                Title: "Docker Volumes",
                File:  "content/data-persistence/05-docker-volumes.md",
            },
        },
    },
    {
        ID:    "networking",
        Title: "Networking",
        Lessons: []Lesson{
            {
                ID:    "docker-networking",
                Title: "Docker Networking",
                File:  "content/networking/06-docker-networking.md",
            },
        },
    },
    {
        ID:    "building-shipping",
        Title: "Building & Shipping",
        Lessons: []Lesson{
            {
                ID:    "writing-dockerfiles",
                Title: "Writing Dockerfiles",
                File:  "content/building-shipping/07-writing-dockerfiles.md",
            },
            {
                ID:    "docker-compose",
                Title: "Docker Compose",
                File:  "content/building-shipping/08-docker-compose.md",
            },
        },
    },
}