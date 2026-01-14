package middlewares

import (
	"bytes"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

// CustomResponseWriter wraps the original http.ResponseWriter and captures the response body
type CustomResponseWriter struct {
	http.ResponseWriter
	body *bytes.Buffer
}

func (w *CustomResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// RequestResponseLogger logs the request and response bodies
func RequestResponseLogger(logger *logrus.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Log request body
			req := c.Request()
			bodyBytes, err := io.ReadAll(req.Body)
			if err != nil {
				return err
			}
			req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			bodyRequest := string(bodyBytes)

			// Capture response body
			res := c.Response()
			resBody := new(bytes.Buffer)
			customResWriter := &CustomResponseWriter{ResponseWriter: res.Writer, body: resBody}
			res.Writer = customResWriter

			// Process request
			err = next(c)
			if err != nil {
				c.Error(err)
			}

			// Log request and response bodies together
			logger.Infof("Request body: %s, Response body: %s", bodyRequest, resBody.String())
			return nil
		}
	}
}
