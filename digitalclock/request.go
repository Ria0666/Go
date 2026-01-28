package main

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

type reqParams struct {
	timeStr    string
	scale      int
	dynamicNow bool
}

var reHHMMSS = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}$`)

func parseRequest(r *http.Request) (reqParams, error) {
	q := r.URL.Query()

	// k: масштаб 1..30
	k := 1
	if s := q.Get("k"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 1 || v > 30 {
			return reqParams{}, errors.New("invalid k")
		}
		k = v
	}

	ts := q.Get("time")
	dyn := false
	if ts == "" {
		ts = time.Now().Format("15:04:05")
		dyn = true
	} else {
		if !reHHMMSS.MatchString(ts) {
			return reqParams{}, errors.New("invalid time")
		}
		if _, err := time.Parse("15:04:05", ts); err != nil {
			return reqParams{}, errors.New("invalid time")
		}
	}

	return reqParams{
		timeStr:    ts,
		scale:      k,
		dynamicNow: dyn,
	}, nil
}
