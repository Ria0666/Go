//go:build !solution

package retryupdate

import (
	"errors"

	"github.com/gofrs/uuid"
	"gitlab.com/slon/shad-go/retryupdate/kvapi"
)

func UpdateValue(c kvapi.Client, key string, updateFn func(oldValue *string) (string, error)) error {
	for {
		st, err := fetchCurrentState(c, key)
		if err != nil {
			if isAuthError(err) {
				return err
			}
			continue
		}

		newVal, err := updateFn(st.value)
		if err != nil {
			return err
		}

		err = performUpdateWithRetry(c, key, st.version, newVal, updateFn)
		if err == nil {
			return nil
		}
		if isAuthError(err) {
			return err
		}
	}
}

type state struct {
	value   *string
	version uuid.UUID
}

func fetchCurrentState(c kvapi.Client, key string) (state, error) {
	resp, err := c.Get(&kvapi.GetRequest{Key: key})
	if err == nil {
		return state{value: &resp.Value, version: resp.Version}, nil
	}
	var apiErr *kvapi.APIError
	if errors.As(err, &apiErr) && errors.Is(apiErr.Err, kvapi.ErrKeyNotFound) {
		return state{value: nil, version: uuid.UUID{}}, nil
	}
	return state{}, err
}

func isAuthError(err error) bool {
	var apiErr *kvapi.APIError
	if errors.As(err, &apiErr) {
		var authErr *kvapi.AuthError
		return errors.As(apiErr.Err, &authErr)
	}
	return false
}

func performUpdateWithRetry(
	c kvapi.Client,
	key string,
	oldVersion uuid.UUID,
	newValue string,
	updateFn func(oldValue *string) (string, error),
) error {
	lastNew := uuid.Must(uuid.NewV4())

	for {
		err := performUpdate(c, key, oldVersion, newValue, lastNew)
		if err == nil {
			return nil
		}

		var apiErr *kvapi.APIError
		if !errors.As(err, &apiErr) {
			continue
		}

		if isAuthError(err) {
			return err
		}

		var conf *kvapi.ConflictError
		if errors.As(apiErr.Err, &conf) {
			if conf.ExpectedVersion == lastNew {
				return nil
			}
			return err
		}

		if errors.Is(apiErr.Err, kvapi.ErrKeyNotFound) {
			oldVersion = uuid.UUID{} // создание
			nv, uerr := updateFn(nil)
			if uerr != nil {
				return uerr
			}
			newValue = nv
			lastNew = uuid.Must(uuid.NewV4())
			continue
		}

		continue
	}
}

func performUpdate(c kvapi.Client, key string, oldVersion uuid.UUID, newValue string, newVer uuid.UUID) error {
	_, err := c.Set(&kvapi.SetRequest{
		Key:        key,
		Value:      newValue,
		OldVersion: oldVersion,
		NewVersion: newVer,
	})
	return err
}
