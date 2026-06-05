package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

type AppConfig struct {
	AppName  string
	Replicas int
}

//go:embed templates/*
var templateFs embed.FS

func main() {

	appName := flag.String("appName", "defaultAppName", "Name of the application to be scaffolded.")
	replicas := flag.Int("replicas", 1, "Number of replicas required for the application")

	flag.Parse()

	if err := createScaffold(*appName, *replicas); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Scaffolded '%s' successfully!\n", *appName)
}

func createScaffold(name string, replicas int) error {
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		return fmt.Errorf("directory '%s' already exists, please choose a different name", name)
	}

	if err := os.Mkdir(name, 0755); err != nil {
		return err
	}

	filename := filepath.Join(name, "deployment.yaml")
	deplTmpl, err := template.ParseFS(templateFs, "templates/deployment.tmpl")
	if err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	config := AppConfig{AppName: name, Replicas: replicas}
	if err := deplTmpl.Execute(file, config); err != nil {
		return err
	}

	return nil
}
