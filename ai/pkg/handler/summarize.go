package handler

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"time"

	"okblog/ai/pkg/database"
	"okblog/ai/pkg/service"

	"github.com/gin-gonic/gin"
)

type SummarizeHandler struct {
	mysql     *database.MySQLClient
	valkey    *database.ValkeyClient
	aiService *service.AIService
}

type SummarizeRequest struct {
	Slug string `json:"slug" binding:"required"`
}

type SummarizeResponse struct {
	Slug        string `json:"slug"`
	Summary     string `json:"summary,omitempty"`
	Cached      bool   `json:"cached"`
	PostCached  bool   `json:"post_cached"`
	ContentHash string `json:"content_hash,omitempty"`
	Message     string `json:"message,omitempty"`
}

func NewSummarizeHandler(mysql *database.MySQLClient, valkey *database.ValkeyClient, aiService *service.AIService) *SummarizeHandler {
	return &SummarizeHandler{
		mysql:     mysql,
		valkey:    valkey,
		aiService: aiService,
	}
}

func (h *SummarizeHandler) Summarize(c *gin.Context) {
	slug := c.Query("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "slug parameter is required",
		})
		return
	}

	ctx := context.Background()

	// Step 1: Get post content (from cache or DB)
	log.Printf("Getting post content for slug %s", slug)
	content, postCached, err := h.getPostContent(ctx, slug)
	if err != nil {
		if err.Error() == "post not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "post not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get post content",
		})
		return
	}

	// Step 2: Calculate SHA256 hash of the content
	contentHash := h.calculateContentHash(content)

	// Step 3: Check summary cache using content hash
	log.Printf("Checking summary cache for slug %s, hash %s", slug, contentHash)
	summaryKey := fmt.Sprintf("ai:summary:hash:%s", contentHash)
	cachedSummary, err := h.valkey.Get(ctx, summaryKey)
	if err != nil {
		log.Printf("Failed to check summary cache: %v", err)
		// Continue without cache check
	}

	if cachedSummary != "" {
		c.JSON(http.StatusOK, SummarizeResponse{
			Slug:        slug,
			Summary:     cachedSummary,
			Cached:      true,
			PostCached:  postCached,
			ContentHash: contentHash,
		})
		return
	}

	// Step 4: Generate summary using DigitalOcean AI
	log.Printf("Generating summary for slug %s, hash %s", slug, contentHash)
	summary, err := h.aiService.SummarizeContent(ctx, content)
	if err != nil {
		log.Printf("Failed to generate summary for slug %s: %v", slug, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate summary",
		})
		return
	}

	// Step 5: Cache the generated summary with 1-day TTL
	log.Printf("Caching summary for slug %s, hash %s, summary: %s", slug, contentHash, summary)
	if err := h.valkey.SetWithTTL(ctx, summaryKey, summary, 24*time.Hour); err != nil {
		log.Printf("Failed to cache summary for hash %s: %v", contentHash, err)
		// Don't fail the request if caching fails, just log it
	}

	c.JSON(http.StatusOK, SummarizeResponse{
		Slug:        slug,
		Summary:     summary,
		Cached:      false,
		PostCached:  postCached,
		ContentHash: contentHash,
	})
}

// getPostContent retrieves post content from cache first, then DB if not cached
func (h *SummarizeHandler) getPostContent(ctx context.Context, slug string) (content string, cached bool, err error) {
	postKey := fmt.Sprintf("ai:post:%s", slug)

	// Try to get from cache first
	cachedContent, err := h.valkey.Get(ctx, postKey)
	if err != nil {
		log.Printf("Failed to check post cache: %v", err)
		// Continue to DB lookup
	}

	if cachedContent != "" {
		return cachedContent, true, nil
	}

	// Get from database
	content, err = h.GetPostContentFromDB(slug)
	if err != nil {
		return "", false, err
	}

	// Cache the post content with 10-minute TTL
	if err := h.valkey.SetWithTTL(ctx, postKey, content, 10*time.Minute); err != nil {
		log.Printf("Failed to cache post content for slug %s: %v", slug, err)
		// Don't fail the request if caching fails
	}

	return content, false, nil
}

// GetPostContentFromDB retrieves the post content from database
func (h *SummarizeHandler) GetPostContentFromDB(slug string) (string, error) {
	query := "SELECT content FROM posts WHERE slug = ?"
	var content string
	err := h.mysql.DB.QueryRow(query, slug).Scan(&content)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("post not found")
		}
		return "", fmt.Errorf("failed to get post content: %w", err)
	}
	return content, nil
}

// calculateContentHash generates SHA256 hash of the content
func (h *SummarizeHandler) calculateContentHash(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

// GetPostContent retrieves the post content for future summarization (legacy method)
func (h *SummarizeHandler) GetPostContent(slug string) (string, error) {
	return h.GetPostContentFromDB(slug)
}
