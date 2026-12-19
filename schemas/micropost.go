package schemas

type PostType string

const (
	PostTypeText  PostType = "TEXT"
	PostTypeMedia PostType = "MEDIA"
	PostTypePoll  PostType = "POLL"
	PostTypeAMA   PostType = "AMA"
	PostTypeLink  PostType = "LINK"
)

type UserMicropostVoteResponse struct {
	UserVoted bool `json:"user_voted"`
}
