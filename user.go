package maxibot

// User represents information about a MAX user
type User struct {
	// These profile fields are present for UserWithPhoto, including chat dialogs.
	Description      *string `json:"description,omitempty"`
	AvatarURL        *string `json:"avatar_url,omitempty"`
	FullAvatarURL    *string `json:"full_avatar_url,omitempty"`
	Name             *string `json:"name,omitempty"` // Deprecated by MAX. Use FirstName and LastName.
	UserID           int64   `json:"user_id"`
	FirstName        string  `json:"first_name"`
	LastName         *string `json:"last_name"`
	Username         *string `json:"username"`
	IsBot            bool    `json:"is_bot"`
	LastActivityTime *int64  `json:"last_activity_time"`
}
