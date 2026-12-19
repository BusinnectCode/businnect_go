package schemas

type Me struct {
	Username string `json:"username"`
}

type Community struct {
	ID           *string `json:"id"`
	Name         string  `json:"name"`
	DisplayName  *string `json:"display_name"`
	Description  *string `json:"description"`
	Image        *string `json:"image"`
	IsPrivate    bool    `json:"is_private"`
	UserIsOwner  bool    `json:"user_is_owner"`
	TotalMembers int64   `json:"total_members"`
	// PostPolicy is MEMBERS, or MODERATORS when only the owner and moderators may start a post.
	PostPolicy string `json:"post_policy"`
	// AllowedTags is empty when every tag may be used.
	AllowedTags []string `json:"allowed_tags"`
	CreatedAt   string   `json:"created_at"`
}

type CommunityListResponse struct {
	List       []Community `json:"list"`
	TotalList  int64       `json:"total_list"`
	TotalPages int64       `json:"total_pages"`
}
