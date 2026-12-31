package maxibot

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ChatMember combines a user profile with its role in one chat.
type ChatMember struct {
	User
	Name           string   `json:"name"`
	Description    *string  `json:"description"`
	AvatarURL      *string  `json:"avatar_url"`
	FullAvatarURL  *string  `json:"full_avatar_url"`
	LastAccessTime int64    `json:"last_access_time"`
	JoinTime       int64    `json:"join_time"`
	IsOwner        bool     `json:"is_owner"`
	IsAdmin        bool     `json:"is_admin"`
	Permissions    []string `json:"permissions"`
	Alias          *string  `json:"alias"`
}

// ChatAdmin specifies the permissions to grant to one member.
type ChatAdmin struct {
	UserID      int64    `json:"user_id"`
	Permissions []string `json:"permissions"`
	Alias       *string  `json:"alias,omitempty"`
}

// MembersOptions selects a page or specific users. Zero Count uses MAX's default.
type MembersOptions struct {
	Count   int
	Marker  *int64
	UserIDs []int64
}

// MemberList is one page of results. A nil Marker ends pagination.
type MemberList struct {
	Members []ChatMember `json:"members"`
	Marker  *int64       `json:"marker"`
}

var ErrMemberNotFound = errors.New("maxibot: member not found")

func (b *Bot) members(ctx context.Context, path string, q url.Values) (*MemberList, error) {
	var page MemberList
	if err := b.request(ctx, http.MethodGet, path, q, nil, &page); err != nil {
		return nil, err
	}
	if page.Members == nil {
		return nil, errors.New("maxibot: missing members list")
	}
	return &page, nil
}

// GetMembers fetches members by ID or page, without combining the two modes.
func (b *Bot) GetMembers(ctx context.Context, id int64, opts MembersOptions) (*MemberList, error) {
	q := url.Values{}
	if opts.Count < 0 || opts.Count > 100 {
		return nil, errors.New("maxibot: member count must be 1–100 or zero for default")
	}
	if opts.Count != 0 {
		q.Set("count", strconv.Itoa(opts.Count))
	}
	if opts.Marker != nil {
		q.Set("marker", strconv.FormatInt(*opts.Marker, 10))
	}
	if opts.UserIDs != nil {
		if len(opts.UserIDs) == 0 || len(q) > 0 {
			return nil, errors.New("maxibot: supply nonempty user IDs without pagination")
		}
		ids := make([]string, len(opts.UserIDs))
		for i, user := range opts.UserIDs {
			if user <= 0 {
				return nil, errors.New("maxibot: invalid user ID")
			}
			ids[i] = strconv.FormatInt(user, 10)
		}
		q.Set("user_ids", strings.Join(ids, ","))
	}
	return b.members(ctx, chatPath(id)+"/members", q)
}

// GetMember looks up one user. An empty result returns ErrMemberNotFound.
func (b *Bot) GetMember(ctx context.Context, id, user int64) (*ChatMember, error) {
	page, err := b.GetMembers(ctx, id, MembersOptions{UserIDs: []int64{user}})
	if err != nil {
		return nil, err
	}
	for i := range page.Members {
		if page.Members[i].UserID == user {
			return &page.Members[i], nil
		}
	}
	return nil, ErrMemberNotFound
}

// GetMembership returns the bot's own role.
func (b *Bot) GetMembership(ctx context.Context, id int64) (*ChatMember, error) {
	var member ChatMember
	if err := b.request(ctx, http.MethodGet, chatPath(id)+"/members/me", nil, nil, &member); err != nil {
		return nil, err
	}
	if member.UserID == 0 {
		return nil, errors.New("maxibot: missing bot membership")
	}
	return &member, nil
}

// GetAdmins lists chat administrators.
func (b *Bot) GetAdmins(ctx context.Context, id int64) ([]ChatMember, error) {
	page, err := b.members(ctx, chatPath(id)+"/members/admins", nil)
	if err != nil {
		return nil, err
	}
	return page.Members, nil
}

// AddMembers invites up to 100 users.
func (b *Bot) AddMembers(ctx context.Context, id int64, users ...int64) error {
	if len(users) == 0 || len(users) > 100 {
		return errors.New("maxibot: provide 1–100 members")
	}
	for _, user := range users {
		if user <= 0 {
			return errors.New("maxibot: invalid user ID")
		}
	}
	return b.action(ctx, http.MethodPost, chatPath(id)+"/members", nil, map[string][]int64{"user_ids": users})
}

// RemoveMember removes a user and optionally blocks rejoining where supported.
func (b *Bot) RemoveMember(ctx context.Context, id, user int64, block bool) error {
	if user <= 0 {
		return errors.New("maxibot: invalid user ID")
	}
	q := url.Values{"user_id": {strconv.FormatInt(user, 10)}, "block": {strconv.FormatBool(block)}}
	return b.action(ctx, http.MethodDelete, chatPath(id)+"/members", q, nil)
}

// SetAdmins assigns permissions to the specified members.
func (b *Bot) SetAdmins(ctx context.Context, id int64, admins ...ChatAdmin) error {
	if len(admins) == 0 || len(admins) > 50 {
		return errors.New("maxibot: provide 1–50 administrators")
	}
	for _, admin := range admins {
		if admin.UserID <= 0 || admin.Permissions == nil {
			return errors.New("maxibot: missing administrator ID or permissions")
		}
	}
	return b.action(ctx, http.MethodPost, chatPath(id)+"/members/admins", nil, map[string][]ChatAdmin{"admins": admins})
}

// RevokeAdmin removes a member's administrator privileges.
func (b *Bot) RevokeAdmin(ctx context.Context, id, user int64) error {
	if user <= 0 {
		return errors.New("maxibot: invalid user ID")
	}
	return b.action(ctx, http.MethodDelete, chatPath(id)+"/members/admins/"+strconv.FormatInt(user, 10), nil, nil)
}

// LeaveChat removes the bot itself from the chat.
func (b *Bot) LeaveChat(ctx context.Context, id int64) error {
	return b.action(ctx, http.MethodDelete, chatPath(id)+"/members/me", nil, nil)
}
