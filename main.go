package main

import (
	"github.com/labstack/echo/v4"
)

func main() {
	echo := echo.New()
	err := echo.Start(":8080")
	if err != nil {
		return
	}
}
