@echo off
mkdir models
mkdir controller
mkdir database
mkdir routes
mkdir config
mkdir repository
mkdir services
type nul > main.go
cd config
type nul > connection.go
cd ..
echo Project structure created!

  