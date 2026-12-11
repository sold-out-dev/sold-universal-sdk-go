package universalsdk

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"github.com/mailru/easyjson"
	"github.com/mailru/easyjson/buffer"
	"github.com/mailru/easyjson/jwriter"
	"github.com/sold-out-dev/sold-universal-sdk-go/internal"
	"net/http"
	"strings"
)

func sendRequest[V easyjson.Marshaler, T easyjson.Unmarshaler](ctx context.Context, s *Session, url string, input V) (response T, err error) {
	response, _, err = sendRequestStatus[V, T](ctx, s, url, input)
	return response, err
}

// sendRequestStatus is sendRequest that also returns the HTTP status code.
func sendRequestStatus[V easyjson.Marshaler, T easyjson.Unmarshaler](ctx context.Context, s *Session, url string, input V) (response T, status int, err error) {
	if s.ApiKey == "" {
		return response, 0, errors.New("missing api key")
	}

	w := jwriter.Writer{
		Flags:        0,
		Error:        nil,
		Buffer:       buffer.Buffer{},
		NoEscapeHTML: true,
	}

	input.MarshalEasyJSON(&w)

	if w.Error != nil {
		return response, 0, w.Error
	}
	payload := w.Buffer.BuildBytes()

	// Compress request payload if payload is large enough
	useCompression := false
	if len(payload) > 1000 {
		compressedPayload, err := compressPayload(payload, s.Compression)
		if err != nil {
			return response, 0, fmt.Errorf("failed to compress request body with %s: %w", s.Compression, err)
		}
		payload = compressedPayload
		useCompression = true
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return response, 0, err
	}

	req.Header.Set("content-type", "application/json")
	req.Header.Set("accept-encoding", string(s.Compression))
	req.Header.Set("x-api-key", s.ApiKey)

	// Set request compression header if used
	if useCompression {
		req.Header.Set("content-encoding", string(s.Compression))
	}

	resp, err := s.Client.Do(req)
	if err != nil {
		return response, 0, err
	}
	defer resp.Body.Close()

	respBody, err := internal.DecompressResponse(resp)
	if err != nil {
		return response, resp.StatusCode, err
	}

	if err := jsoniter.Unmarshal(respBody, &response); err != nil {
		snippet := strings.TrimSpace(string(respBody))
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return response, resp.StatusCode, fmt.Errorf("invalid JSON response (HTTP %d): %s: %w", resp.StatusCode, snippet, err)
	}

	return response, resp.StatusCode, nil
}

// compressPayload compresses the payload using the specified compression algorithm
func compressPayload(payload []byte, compression CompressionType) ([]byte, error) {
	switch compression {
	case CompressionZstd:
		return internal.CompressZstd(payload)
	case CompressionGzip:
		return internal.CompressGzip(payload)
	default:
		return nil, fmt.Errorf("unsupported compression type: %s", compression)
	}
}
