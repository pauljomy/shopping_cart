package main

import "net/http"

func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, status int, message any) {
	env := map[string]any{
		"error": message,
	}

	err := app.writeJSON(w, status, env, nil)
	if err != nil {
		app.logger.Error("Server Error", "method", r.Method, "uri", r.URL.RequestURI(), "error", err)
	}
}

func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Error("Server Error", "method", r.Method, "uri", r.URL.RequestURI(), "error", err)
	message := "sever encountered a problem and could not process your request"
	app.errorResponse(w, r, http.StatusInternalServerError, message)
}

func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	app.logger.Error("Not Found", "method", r.Method, "uri", r.URL.RequestURI())
	message := "the requested resource could not be found"
	app.errorResponse(w, r, http.StatusNotFound, message)
}
