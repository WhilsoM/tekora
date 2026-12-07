package product

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	"github.com/WhilsoM/tekora/services/gateway/internal/httpjson"
)

const (
	productMediaUploadTimeout = 2 * time.Minute

	maxProductMediaSize = 25 << 20  // 25 MiB
	grpcChunkSize       = 256 << 10 // 256 KiB
)

func (h *ProductClient) UploadProductMedia(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Get product ID from URL.
	id, ok := parseProductID(w, r)
	if !ok {
		return
	}

	// 2. Limit request size.
	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxProductMediaSize,
	)

	// #nosec G120 -- Request body is bounded by MaxBytesReader above.
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError

		if errors.As(err, &maxErr) {
			httpjson.WriteJSONError(
				w,
				http.StatusRequestEntityTooLarge,
				"file_too_large",
				"upload request exceeds the maximum allowed size",
			)
			return
		}

		httpjson.WriteJSONError(
			w,
			http.StatusBadRequest,
			"invalid_multipart",
			"invalid multipart request",
		)
		return
	}

	if r.MultipartForm != nil {
		defer func() {
			_ = r.MultipartForm.RemoveAll()
		}()
	}

	// 4. Extract file.
	file, header, err := r.FormFile("file")
	if err != nil {
		httpjson.WriteJSONError(
			w,
			http.StatusBadRequest,
			"missing_file",
			"file is required",
		)
		return
	}

	defer func() {
		if err := file.Close(); err != nil {
			slog.Warn(
				"failed to close uploaded product media",
				"error", err,
			)
		}
	}()

	if header.Size <= 0 {
		httpjson.WriteJSONError(
			w,
			http.StatusBadRequest,
			"empty_file",
			"file must not be empty",
		)
		return
	}

	// 5. Determine media type.
	var mediaType productpb.ProductMediaType

	switch strings.TrimSpace(r.FormValue("media_type")) {
	case "", "image":
		mediaType = productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_IMAGE

	case "video":
		mediaType = productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_VIDEO

	default:
		httpjson.WriteJSONError(
			w,
			http.StatusBadRequest,
			"invalid_media_type",
			"media_type must be image or video",
		)
		return
	}

	// 6. Parse media position.
	var position int64

	positionValue := r.FormValue("position")
	if positionValue != "" {
		position, err = strconv.ParseInt(positionValue, 10, 32)
		if err != nil || position < 0 || position > 32767 {
			httpjson.WriteJSONError(
				w,
				http.StatusBadRequest,
				"invalid_position",
				"position must be between 0 and 32767",
			)
			return
		}
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// 7. Open gRPC client stream.
	ctx, cancel := context.WithTimeout(
		r.Context(),
		productMediaUploadTimeout,
	)
	defer cancel()

	stream, err := h.client.UploadProductMedia(ctx)
	if err != nil {
		h.handleGRPCError(w, "start product media upload", err)
		return
	}

	// 8. Send metadata first.
	err = stream.Send(&productpb.UploadProductMediaRequest{
		Payload: &productpb.UploadProductMediaRequest_Metadata{
			Metadata: &productpb.UploadProductMediaMetadata{
				ProductId:        id,
				MediaType:        mediaType,
				OriginalFilename: header.Filename,
				ContentType:      contentType,
				Size:             header.Size,
				Position:         int32(position),
			},
		},
	})

	if err != nil {
		h.handleGRPCError(w, "send product media metadata", err)
		return
	}

	// 9. Stream file in chunks.
	buffer := make([]byte, grpcChunkSize)

	for {
		n, readErr := file.Read(buffer)

		if n > 0 {
			err := stream.Send(
				&productpb.UploadProductMediaRequest{
					Payload: &productpb.UploadProductMediaRequest_Chunk{
						Chunk: &productpb.UploadProductMediaChunk{
							Data: buffer[:n],
						},
					},
				},
			)

			if err != nil {
				h.handleGRPCError(w, "send product media chunk", err)
				return
			}
		}

		if errors.Is(readErr, io.EOF) {
			break
		}

		if readErr != nil {
			httpjson.WriteJSONError(
				w,
				http.StatusBadRequest,
				"file_read_error",
				"failed to read uploaded file",
			)
			return
		}
	}

	// 10. Close sending side and receive response.
	response, err := stream.CloseAndRecv()
	if err != nil {
		h.handleGRPCError(w, "finish product media upload", err)
		return
	}

	if response == nil {
		httpjson.WriteJSONError(
			w,
			http.StatusBadGateway,
			"invalid_service_response",
			"invalid response from product service",
		)
		return
	}

	// 11. Return response.
	res := UploadProductMediaResponse{
		MediaID:   response.GetMediaId(),
		ObjectKey: response.GetObjectKey(),
	}

	if err := httpjson.MyJSONResponse(
		w,
		http.StatusCreated,
		res,
	); err != nil {
		httpjson.WriteJSONError(
			w,
			http.StatusInternalServerError,
			"response_error",
			"failed to encode upload response",
		)
	}
}
