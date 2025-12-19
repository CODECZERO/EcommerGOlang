package json

import (
	"encoding/json"
	"errors"
	"net/http"
)

func Write(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(status)
	_=json.NewEncoder(w).Encode(data)
}

func ReadJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return err
	}

	if dec.More() {
		return errors.New("multiple JSON objects in body")
	}

	return nil
}

