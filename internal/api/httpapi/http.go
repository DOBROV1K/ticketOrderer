package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"ticketOrderer/internal/models"
	"ticketOrderer/internal/services/catalogService"
)

type jsonMarshaler struct {
	runtime.JSONBuiltin
}

func (jsonMarshaler) Marshal(value any) ([]byte, error) {
	kind := reflect.ValueOf(value)
	if kind.Kind() == reflect.Slice && kind.IsNil() {
		return []byte("[]"), nil
	}
	return json.Marshal(value)
}

func (jsonMarshaler) NewDecoder(reader io.Reader) runtime.Decoder {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	return singleJSONDecoder{decoder}
}

type singleJSONDecoder struct {
	*json.Decoder
}

func (decoder singleJSONDecoder) Decode(value any) error {
	if err := decoder.Decoder.Decode(value); err != nil {
		return err
	}
	err := decoder.Decoder.Decode(new(json.RawMessage))
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("request body must be a single JSON object")
}

func NewGateway() *runtime.ServeMux {
	return runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.HTTPBodyMarshaler{Marshaler: &jsonMarshaler{}}),
		runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
			key = strings.ToLower(key)
			return key, key == "x-user-id" || key == "x-role"
		}),
		runtime.WithOutgoingHeaderMatcher(func(key string) (string, bool) {
			return key, key == "location" || key == "cache-control"
		}),
		runtime.WithForwardResponseOption(func(ctx context.Context, w http.ResponseWriter, _ proto.Message) error {
			meta, _ := runtime.ServerMetadataFromContext(ctx)
			if values := meta.HeaderMD.Get("x-http-code"); len(values) == 1 && values[0] == "201" {
				w.WriteHeader(http.StatusCreated)
			}
			return nil
		}),
		runtime.WithErrorHandler(func(_ context.Context, _ *runtime.ServeMux, _ runtime.Marshaler,
			w http.ResponseWriter, _ *http.Request, err error) {
			rpcStatus := status.Convert(err)
			code := runtime.HTTPStatusFromCode(rpcStatus.Code())
			var httpErr *runtime.HTTPStatusError
			if errors.As(err, &httpErr) {
				code = httpErr.HTTPStatus
				rpcStatus = status.Convert(httpErr.Err)
			}
			writeError(w, code, rpcStatus.Message())
		}),
	)
}

func BodyLimit(next http.Handler, max int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > max {
			writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, max)
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		slog.Error("write JSON error", "error", err)
	}
}

func Created(ctx context.Context, location string) {
	_ = grpc.SetHeader(ctx, metadata.Pairs("x-http-code", "201", "location", location))
}

func UserID(ctx context.Context) (int64, error) {
	values := metadata.ValueFromIncomingContext(ctx, "x-user-id")
	if len(values) == 1 {
		id, err := strconv.ParseInt(values[0], 10, 64)
		if err == nil && id > 0 {
			return id, nil
		}
	}
	return 0, status.Error(codes.Unauthenticated, "a positive X-User-ID is required")
}

func ServiceError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, models.ErrInvalidInput), errors.Is(err, catalogService.ErrInvalidEvent):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrEventNotFound), errors.Is(err, models.ErrSeatNotFound),
		errors.Is(err, models.ErrOrderNotFound), errors.Is(err, models.ErrTicketNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrSeatTaken), errors.Is(err, models.ErrOrderExpired), errors.Is(err, models.ErrTicketUsed):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, models.ErrUpstream):
		return status.Error(codes.Unavailable, "catalog unavailable")
	default:
		slog.ErrorContext(ctx, "request failed", "error", err)
		return status.Error(codes.Internal, "internal server error")
	}
}
