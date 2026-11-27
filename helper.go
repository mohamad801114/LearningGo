package main

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"strconv"
)

func (app *application) serverError(w http.ResponseWriter, e error) {
	trace := fmt.Sprintf("%s\n%s", e.Error(), debug.Stack())
	_ = app.errorLog.Output(2, trace)

	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
func (app *application) readIntWithDefaultValue(r *http.Request, key string, defaultValue int) int {
	val, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return defaultValue
	}
	return val
}
func (app *application) getUserFromContext(ctx context.Context) *User {
	user, ok := ctx.Value(contextUserKey).(*User)
	if !ok {
		panic("user not found")
	}
	return user
}
