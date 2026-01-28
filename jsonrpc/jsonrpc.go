//go:build !solution

package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
)

var (
	contextType = reflect.TypeOf((*context.Context)(nil)).Elem()
	errorType   = reflect.TypeOf((*error)(nil)).Elem()
)

func MakeHandler(service interface{}) http.Handler {
	sv := reflect.ValueOf(service)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		method := sv.MethodByName(name)
		if !method.IsValid() {
			http.Error(w, "no such method", http.StatusNotFound)
			return
		}

		mt := method.Type()
		if mt.NumIn() != 2 || mt.NumOut() != 2 ||
			mt.In(0) != contextType ||
			mt.In(1).Kind() != reflect.Ptr ||
			mt.Out(1) != errorType {
			http.Error(w, "bad method signature", http.StatusInternalServerError)
			return
		}

		reqVal := reflect.New(mt.In(1).Elem())
		if err := json.NewDecoder(r.Body).Decode(reqVal.Interface()); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		out := method.Call([]reflect.Value{reflect.ValueOf(r.Context()), reqVal})

		if !out[1].IsNil() {
			err := out[1].Interface().(error)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(out[0].Interface()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}

func Call(ctx context.Context, endpoint string, method string, req, rsp interface{}) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}

	url := strings.TrimRight(endpoint, "/") + "/" + method
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer func(body io.Closer) {
		_ = body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		if len(body) == 0 {
			return errors.New(http.StatusText(resp.StatusCode))
		}
		return errors.New(string(body))
	}

	if rsp == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}

	return json.NewDecoder(resp.Body).Decode(rsp)
}
