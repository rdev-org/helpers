package response

import (
	"encoding/json"
	"log"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func setHeader(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func ResponseOk(w http.ResponseWriter, data any) {
	setHeader(w, http.StatusOK, data)
}

func ResponseCreated(w http.ResponseWriter, data any) {
	setHeader(w, http.StatusCreated, data)
}

func ResponseError(w http.ResponseWriter, statusCode int, message string) {
	setHeader(w, statusCode, map[string]string{"error": message})
}

func ResponseParseGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		log.Printf("Expected a gRPC status error, got %v", err)
	}

	ResponseError(w, parseGRPCCode(st.Code()), st.Message())
}

func parseGRPCCode(code codes.Code) int {
	var statusCode int
	switch code {
	case 3:
		statusCode = http.StatusBadRequest
	default:
		statusCode = http.StatusInternalServerError
	}

	return statusCode
}
