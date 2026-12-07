package transport

import (
	"errors"
	"fmt"
	"io"
	"log/slog"

	productpb "github.com/WhilsoM/tekora/pkg/gen/product"
	"github.com/WhilsoM/tekora/services/product/internal/core"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *productServer) UploadProductMedia(
	stream productpb.ProductService_UploadProductMediaServer,
) error {
	first, err := stream.Recv()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return status.Error(
				codes.InvalidArgument,
				"upload metadata is required",
			)
		}

		return status.Errorf(
			codes.InvalidArgument,
			"receive upload metadata: %v",
			err,
		)
	}

	metadata := first.GetMetadata()
	if metadata == nil {
		return status.Error(
			codes.InvalidArgument,
			"first message must contain metadata",
		)
	}

	payload, err := mediaPayloadFromProto(metadata)
	if err != nil {
		return err
	}

	// 2. Create a pipe between gRPC receiver and Core.
	reader, writer := io.Pipe()

	receiveErr := make(chan error, 1)

	// 3. Receive chunks in a separate goroutine.
	go func() {
		for {
			req, err := stream.Recv()

			if errors.Is(err, io.EOF) {
				_ = writer.Close()
				receiveErr <- nil
				return
			}

			if err != nil {
				receiveErrValue := fmt.Errorf(
					"receive upload chunk: %w",
					err,
				)

				_ = writer.CloseWithError(receiveErrValue)
				receiveErr <- receiveErrValue
				return
			}

			chunk := req.GetChunk()
			if chunk == nil {
				receiveErrValue := status.Error(
					codes.InvalidArgument,
					"expected file chunk after metadata",
				)

				_ = writer.CloseWithError(receiveErrValue)
				receiveErr <- receiveErrValue
				return
			}

			data := chunk.GetData()
			if len(data) == 0 {
				continue
			}

			if _, err := writer.Write(data); err != nil {
				receiveErrValue := fmt.Errorf(
					"write upload chunk to pipe: %w",
					err,
				)

				_ = writer.CloseWithError(receiveErrValue)
				receiveErr <- receiveErrValue
				return
			}
		}
	}()

	// 4. Core reads directly from the pipe.
	media, err := s.svc.UploadProductMedia(
		stream.Context(),
		payload,
		reader,
	)

	if err != nil {
		// Unblock the producer if Core exits early.
		_ = reader.CloseWithError(err)
		slog.Error(
			"upload product media failed",
			"product_id", payload.ProductID,
			"error", err,
		)
		return toGRPCError(err)
	}

	_ = reader.Close()

	// Core must consume the stream through EOF before returning.
	if err := <-receiveErr; err != nil {
		slog.Error(
			"receive product media stream failed",
			"product_id", payload.ProductID,
			"error", err,
		)
		return toGRPCError(err)
	}

	// 5. Return the result.
	return stream.SendAndClose(
		&productpb.UploadProductMediaResponse{
			MediaId:   media.ID,
			ObjectKey: media.ObjectKey,
		},
	)
}

func mediaPayloadFromProto(
	metadata *productpb.UploadProductMediaMetadata,
) (core.UploadProductMediaPayload, error) {
	var mediaType core.MediaType

	switch metadata.GetMediaType() {
	case productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_IMAGE:
		mediaType = core.MediaTypeImage

	case productpb.ProductMediaType_PRODUCT_MEDIA_TYPE_VIDEO:
		mediaType = core.MediaTypeVideo

	default:
		return core.UploadProductMediaPayload{}, status.Error(
			codes.InvalidArgument,
			"unsupported media type",
		)
	}

	position := metadata.GetPosition()

	if position < 0 || position > 32767 {
		return core.UploadProductMediaPayload{}, status.Error(
			codes.InvalidArgument,
			"invalid media position",
		)
	}

	return core.UploadProductMediaPayload{
		ProductID:        metadata.GetProductId(),
		MediaType:        mediaType,
		OriginalFilename: metadata.GetOriginalFilename(),
		ContentType:      metadata.GetContentType(),
		Size:             metadata.GetSize(),
		Position:         int16(position),
	}, nil
}
