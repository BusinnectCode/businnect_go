package schemas

type AdminBlogArticle map[string]any

type AdminBlogCategory string

const (
	AdminBlogCategoryAnnouncement AdminBlogCategory = "ANNOUNCEMENT"
	AdminBlogCategoryGuide        AdminBlogCategory = "GUIDE"
	AdminBlogCategoryCommunity    AdminBlogCategory = "COMMUNITY"
	AdminBlogCategorySecurity     AdminBlogCategory = "SECURITY"
	AdminBlogCategoryInsights     AdminBlogCategory = "INSIGHTS"
	AdminBlogCategoryNetworking   AdminBlogCategory = "NETWORKING"
	AdminBlogCategoryFounders     AdminBlogCategory = "FOUNDERS"
	AdminBlogCategoryFreelance    AdminBlogCategory = "FREELANCE"
	AdminBlogCategoryJobs         AdminBlogCategory = "JOBS"
	AdminBlogCategoryProduct      AdminBlogCategory = "PRODUCT"
	AdminBlogCategoryPartnerships AdminBlogCategory = "PARTNERSHIPS"
	AdminBlogCategorySuccessStory AdminBlogCategory = "SUCCESS_STORY"
	AdminBlogCategoryOther        AdminBlogCategory = "OTHER"
)

type AdminBlogListItem struct {
	ID          *string           `json:"id"`
	Body        string            `json:"body"`
	Category    AdminBlogCategory `json:"category"`
	Cover       string            `json:"cover"`
	IsFeatured  bool              `json:"is_featured"`
	Language    *string           `json:"language"`
	PublishedAt string            `json:"published_at"`
	UpdatedAt   *string           `json:"updated_at"`
	Slug        string            `json:"slug"`
	Summary     string            `json:"summary"`
	Title       string            `json:"title"`
	VoteCount   int64             `json:"vote_count"`
	// Author is nil when the article is by the platform itself.
	Author *BlogAuthor `json:"author"`
}

type BlogAuthor struct {
	Username     string  `json:"username"`
	BusinessName *string `json:"business_name"`
	ProfileImage *string `json:"profile_image"`
	IsVerified   bool    `json:"is_verified"`
}

type AdminBlogListResponse struct {
	List       []AdminBlogListItem `json:"list"`
	TotalList  int64               `json:"total_list"`
	TotalPages int64               `json:"total_pages"`
}
