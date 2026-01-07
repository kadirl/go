package main

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
)

func main() {
    // Echo instance
    e := echo.New()

    // Routes
    e.GET("/string", func (c echo.Context) error {
        return c.String(http.StatusOK, "Hello, World!")
    })

    e.GET("/json", func (c echo.Context) error {
        return c.JSON(http.StatusOK, map[string]string{
            "message": "Hello, World!",
            "staus": "200",
        })
    })

    e.POST("/echo", func (c echo.Context) error {
        // From what I understood, it creates a struct with a key "Message",
        // of type string designated for a json value with a key "message".
        var input struct {
            Message string `json:"message"`
        }
        
        // Then I need to parse whay I got inside this request, which I can 
        // achieve using bind and providing it an address of an input var with
        // an anon struct.

        // So it looks like bind function might return some error to me,
        // which I must first check.

        if err := c.Bind(&input); err != nil {
            return c.JSON(http.StatusBadRequest, map[string]string{
                "details": "Nuh uh",
            })
        }

        return c.JSON(http.StatusOK, map[string]string{
            "echo": input.Message,
        })
    })

    // Start server
    if err := e.Start(":8080"); err != nil && !errors.Is(err, http.ErrServerClosed) {
        slog.Error("failed to start server", "error", err)
    }
}
