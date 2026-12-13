package main

type Lesson struct {
    ID    string
    Title string
    File  string
}


var lessons = []Lesson{
    {
        ID:    "docker-basics",
        Title: "Docker Basics",
        File:  "content/fundamentals/01-docker-basics.md",
    },
}