package schemas

// MyBlog is one of your own articles. Status is DRAFT, PENDING_REVIEW, APPROVED or REJECTED.
type MyBlog struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Slug            string            `json:"slug"`
	Body            string            `json:"body"`
	Category        AdminBlogCategory `json:"category"`
	Summary         string            `json:"summary"`
	Cover           *string           `json:"cover"`
	IsFeatured      bool              `json:"is_featured"`
	IsUnlisted      bool              `json:"is_unlisted"`
	Language        *string           `json:"language"`
	Status          string            `json:"status"`
	RejectionReason *string           `json:"rejection_reason"`
	CreatedAt       string            `json:"created_at"`
	UpdatedAt       *string           `json:"updated_at"`
	PublishedAt     *string           `json:"published_at"`
}

type MyBlogListResponse struct {
	List       []MyBlog `json:"list"`
	TotalList  int64    `json:"total_list"`
	TotalPages int64    `json:"total_pages"`
}

// CreateBlogRequest needs Title, Category and Body. Body is Markdown.
type CreateBlogRequest struct {
	Title    string            `json:"title"`
	Category AdminBlogCategory `json:"category"`
	Body     string            `json:"body"`
	// CoverImage is a link, such as the one from File.Upload, or a base64 data URL.
	CoverImage *string `json:"cover_image,omitempty"`
	// SubmitForReview true publishes at once. False keeps the article a private draft.
	SubmitForReview bool `json:"submit_for_review"`
	// IsUnlisted true makes the article readable by its link only.
	IsUnlisted *bool   `json:"is_unlisted,omitempty"`
	Language   *string `json:"language,omitempty"`
}

type UpdateBlogRequest struct {
	ID string `json:"id"`
	CreateBlogRequest
}

// UploadedFile holds the link of a stored image in File.
type UploadedFile struct {
	ID           string  `json:"id"`
	File         string  `json:"file"`
	FilePublicID string  `json:"file_public_id"`
	FileType     string  `json:"file_type"`
	Name         *string `json:"name"`
	Description  *string `json:"description"`
	Priority     int64   `json:"priority"`
	CreatedAt    string  `json:"created_at"`
}
