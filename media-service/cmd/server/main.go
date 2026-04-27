package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	mediav1 "anniversary-backend/media-service/gen/media/v1"
	"anniversary-backend/media-service/gen/media/v1/mediav1connect"
)

type mediaServer struct{}

func (s *mediaServer) UploadMedia(
	_ context.Context,
	req *connect.Request[mediav1.UploadMediaRequest],
) (*connect.Response[mediav1.UploadMediaResponse], error) {
	fmt.Println("UploadMedia called:", req.Msg.Filename, req.Msg.MimeType, len(req.Msg.Data))
	if len(req.Msg.Data) == 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("empty file"))
	}

	if len(req.Msg.Data) > 25*1024*1024 {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("file too large"))
	}

	if err := os.MkdirAll("./uploads", 0755); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	ext := filepath.Ext(req.Msg.Filename)
	if ext == "" {
		ext = mimeToExt(req.Msg.MimeType)
	}

	name := uuid.NewString() + ext
	fullPath := filepath.Join("./uploads", name)

	if err := os.WriteFile(fullPath, req.Msg.Data, 0644); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	publicBase := os.Getenv("PUBLIC_BASE_URL")
	if publicBase == "" {
		publicBase = "http://localhost:8083"
	}

	res := connect.NewResponse(&mediav1.UploadMediaResponse{
		MediaId:  name,
		Url:      publicBase + "/files/" + name,
		MimeType: req.Msg.MimeType,
	})

	return res, nil
}

func (s *mediaServer) DeleteMedia(
	_ context.Context,
	req *connect.Request[mediav1.DeleteMediaRequest],
) (*connect.Response[mediav1.DeleteMediaResponse], error) {
	if req.Msg.MediaId == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("media_id required"))
	}

	path := filepath.Join("./uploads", filepath.Base(req.Msg.MediaId))
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&mediav1.DeleteMediaResponse{Ok: true}), nil
}

func mimeToExt(mime string) string {
	switch strings.ToLower(mime) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	default:
		return ""
	}
}

func cors(next http.Handler) http.Handler {
	origin := os.Getenv("FRONTEND_ORIGIN")
	if origin == "" {
		origin = "http://localhost:3000"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set(
			"Access-Control-Allow-Headers",
			"Content-Type, X-Grpc-Web, X-User-Agent, Connect-Protocol-Version, Connect-Timeout-Ms, Grpc-Timeout",
		)
		w.Header().Set(
			"Access-Control-Expose-Headers",
			"Grpc-Status, Grpc-Message, Grpc-Status-Details-Bin, Content-Type",
		)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()

	path, handler := mediav1connect.NewMediaServiceHandler(&mediaServer{})
	mux.Handle(path, cors(handler))
	mux.Handle("/files/", http.StripPrefix("/files/", http.FileServer(http.Dir("./uploads"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	fmt.Printf("media-service listening on http://localhost:%s\n", port)
	http.ListenAndServe(":"+port, mux)
}