package maxibot

// User represents information about a MAX user
type User struct {
	UserID           int64   `json:"user_id"`
	FirstName        string  `json:"first_name"`
	LastName         *string `json:"last_name"`
	Username         *string `json:"username"`
	IsBot            bool    `json:"is_bot"`
	LastActivityTime *int64  `json:"last_activity_time"`
}
