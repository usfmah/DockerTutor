package main

import "embed"

//go:embed content
var lessonFiles embed.FS


func LoadLesson(path string) (string, error) {
    data, err := lessonFiles.ReadFile(path)
    if err != nil {
        return "", err
    }

    return string(data), nil
}