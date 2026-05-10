package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"

	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
)

// allowedImageMIME is the set of accepted MIME types for image upload (T-7-03).
var allowedImageMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

// ImageUploadHandler returns an http.HandlerFunc that:
// 1. Reads X-User-Id header for auth
// 2. Parses multipart form (10 MB max)
// 3. Validates MIME type against allowlist (T-7-03)
// 4. Uploads image to MinIO
// 5. Creates post with post_type="image" via PostRepository
// 6. Updates the post's image_url via PostRepository.UpdateImageURL
// 7. Returns JSON response with post data
func ImageUploadHandler(
	minioClient *minio.Client,
	postRepo repository.PostRepository,
	communityRepo repository.CommunityRepository,
	bucket string,
	minioEndpoint string,
	logger *zap.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Auth: X-User-Id from Traefik (or manual header in dev)
		userID := r.Header.Get("X-User-Id")
		if userID == "" {
			http.Error(w, "unauthenticated", http.StatusUnauthorized)
			return
		}

		// Parse multipart form — 10 MB max (T-7-03)
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "file too large or invalid form", http.StatusBadRequest)
			return
		}

		// Required form fields
		communityID := r.FormValue("community_id")
		title := r.FormValue("title")
		if communityID == "" || title == "" {
			http.Error(w, "community_id and title are required", http.StatusBadRequest)
			return
		}

		// Membership + ban check
		isMember, err := communityRepo.IsMember(r.Context(), communityID, userID)
		if err != nil {
			logger.Error("IsMember check failed", zap.Error(err))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if !isMember {
			http.Error(w, "must be a community member to post", http.StatusForbidden)
			return
		}

		isBanned, err := communityRepo.IsBanned(r.Context(), communityID, userID)
		if err != nil {
			logger.Error("IsBanned check failed", zap.Error(err))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if isBanned {
			http.Error(w, "you are banned from this community", http.StatusForbidden)
			return
		}

		// File extraction
		file, header, err := r.FormFile("image")
		if err != nil {
			http.Error(w, "image field required", http.StatusBadRequest)
			return
		}
		defer file.Close() //nolint:errcheck

		// MIME type validation — T-7-03 mitigation.
		// Detect the real MIME type from the first 512 bytes of the uploaded file;
		// do NOT trust the client-supplied Content-Type header (CR-03 fix).
		buf := make([]byte, 512)
		n, _ := file.Read(buf)
		detectedType := http.DetectContentType(buf[:n])
		if !allowedImageMIME[detectedType] {
			http.Error(w, "only image/jpeg, image/png, image/gif, image/webp are allowed", http.StatusBadRequest)
			return
		}
		// Reconstruct a full reader that includes the already-read bytes.
		fullReader := io.MultiReader(bytes.NewReader(buf[:n]), file)

		// Generate unique object key
		ext := filepath.Ext(header.Filename)
		if ext == "" {
			ext = ".bin"
		}
		objectKey := uuid.NewString() + ext

		// Upload to MinIO
		_, err = minioClient.PutObject(r.Context(), bucket, objectKey, fullReader, -1,
			minio.PutObjectOptions{ContentType: detectedType})
		if err != nil {
			logger.Error("minio PutObject failed", zap.String("key", objectKey), zap.Error(err))
			http.Error(w, "upload failed", http.StatusInternalServerError)
			return
		}

		// Construct public image URL
		imageURL := fmt.Sprintf("http://%s/%s/%s", minioEndpoint, bucket, objectKey)

		// Create post with type "image"
		post, err := postRepo.CreatePost(r.Context(), communityID, userID, title, nil, nil, "image")
		if err != nil {
			logger.Error("CreatePost failed for image upload", zap.Error(err))
			http.Error(w, "failed to create post", http.StatusInternalServerError)
			return
		}

		// Set image_url on the post
		if err := postRepo.UpdateImageURL(r.Context(), post.ID, imageURL); err != nil {
			logger.Error("UpdateImageURL failed", zap.String("post_id", post.ID), zap.Error(err))
			// Post was created — log error but still return success with the post_id
		}

		// JSON response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{ //nolint:errcheck
			"post_id":   post.ID,
			"image_url": imageURL,
		})
	}
}
