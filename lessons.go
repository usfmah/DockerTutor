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
        },
    },
}