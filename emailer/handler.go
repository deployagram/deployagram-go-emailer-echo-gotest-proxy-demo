package emailer

import (
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

// EmailPath is the only path the Emailer serves.
const EmailPath = "/Emailer/email"

// NewHandler serves POST /Emailer/email with Echo: 204 for a valid email, 400 for a malformed body, 405 for any
// other method, and 404 for any other path.
func NewHandler() http.Handler {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Any(EmailPath, handleEmail)
	return e
}

func handleEmail(c echo.Context) error {
	if c.Request().Method != http.MethodPost {
		return writeStatus(c, http.StatusMethodNotAllowed)
	}
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return writeStatus(c, http.StatusBadRequest)
	}
	email, err := ParseEmail(body)
	if errors.Is(err, ErrMalformedEmail) {
		log.Printf("Rejected malformed email request: %v", err)
		return writeStatus(c, http.StatusBadRequest)
	}
	if err != nil {
		return writeStatus(c, http.StatusInternalServerError)
	}
	log.Printf("Received email for %s with subject %q: %s", email.Email, email.Subject, email.Body)
	return writeStatus(c, http.StatusNoContent)
}

func writeStatus(c echo.Context, status int) error {
	c.Response().Header().Set("Content-Type", "application/json")
	return c.NoContent(status)
}
