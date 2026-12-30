package parse

import (
	"net/http"

	"google.golang.org/protobuf/types/known/structpb"
)

func ParseCtxToStruct(r *http.Request) (*structpb.Struct, error) {
	context, err := ToProtoStruct(map[string]string{
		"IPAddress": r.RemoteAddr,
		"UserAgent": r.UserAgent(),
		"Referer":   r.Referer(),
	})

	return context, err
}
