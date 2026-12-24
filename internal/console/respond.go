package console

import (
	"encoding/json"
	"errors"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxBodyBytes = 2 << 20

type problem struct {
	Status  int    `json:"-"`
	Message string `json:"message"`
}

func (p *problem) Error() string { return p.Message }

func badRequest(message string) error { return &problem{http.StatusBadRequest, message} }

func notFound(message string) error { return &problem{http.StatusNotFound, message} }

func conflict(message string) error { return &problem{http.StatusConflict, message} }

type action func(w http.ResponseWriter, r *http.Request) error

func (handle action) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := handle(w, r); err != nil {
		writeError(w, err)
	}
}

func writeJSON(w http.ResponseWriter, code int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	return json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, err error) {
	known, ok := errors.AsType[*problem](err)
	if !ok {
		known = fromStatus(err)
	}
	_ = writeJSON(w, known.Status, known)
}

func fromStatus(err error) *problem {
	st, _ := status.FromError(err)
	switch st.Code() {
	case codes.InvalidArgument:
		return &problem{http.StatusBadRequest, st.Message()}
	case codes.Unauthenticated, codes.PermissionDenied:
		return &problem{http.StatusForbidden, "The console token may not do this: " + st.Message()}
	case codes.NotFound:
		return &problem{http.StatusNotFound, st.Message()}
	case codes.AlreadyExists, codes.Aborted, codes.FailedPrecondition:
		return &problem{http.StatusConflict, st.Message()}
	case codes.ResourceExhausted:
		return &problem{http.StatusRequestEntityTooLarge, st.Message()}
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled:
		return &problem{http.StatusServiceUnavailable, "No leader accepted the request. A majority of the nodes must be running."}
	default:
		return &problem{http.StatusInternalServerError, st.Message()}
	}
}

func readBody[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var body T
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return body, badRequest("The request is not valid JSON or is too large.")
	}
	return body, nil
}
