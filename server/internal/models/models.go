package models

import "time"

type User struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	Username           string    `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Email              string    `gorm:"size:128;index" json:"email"`
	PasswordHash       string    `gorm:"size:255;not null" json:"-"`
	Role               string    `gorm:"size:16;default:student" json:"role"`
	Status             string    `gorm:"size:16;default:active" json:"status"`
	Avatar             string    `gorm:"size:255" json:"avatar"`
	TokenVersion       uint      `gorm:"default:1" json:"-"`
	MustChangePassword bool      `gorm:"default:false" json:"must_change_password"`
	CreatedAt          time.Time `json:"created_at"`
}

type AdminLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Username  string    `gorm:"size:64" json:"username"`
	Method    string    `gorm:"size:16" json:"method"`
	Path      string    `gorm:"size:255" json:"path"`
	Status    int       `json:"status"`
	IP        string    `gorm:"size:64" json:"ip"`
	CreatedAt time.Time `json:"created_at"`
}

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Slug        string    `gorm:"uniqueIndex;size:64;not null" json:"slug"`
	Icon        string    `gorm:"size:32" json:"icon"`
	Description string    `gorm:"size:255" json:"description"`
	Sort        int       `gorm:"default:0" json:"sort"`
	CreatedAt   time.Time `json:"created_at"`
}

type Course struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CategoryID uint      `gorm:"index;not null" json:"category_id"`
	Category   Category  `gorm:"foreignKey:CategoryID" json:"category"`
	OwnerID    *uint     `gorm:"index" json:"owner_id"`
	Owner      *User     `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Title      string    `gorm:"size:200;not null" json:"title"`
	Slug       string    `gorm:"uniqueIndex;size:120;not null" json:"slug"`
	Summary    string    `gorm:"size:500" json:"summary"`
	Cover      string    `gorm:"size:255" json:"cover"`
	Level      string    `gorm:"size:16;default:beginner" json:"level"`
	Tags       string    `gorm:"size:255" json:"-"`
	Sort       int       `gorm:"default:0;index:idx_course_status_sort,priority:2" json:"sort"`
	Status     string    `gorm:"size:16;default:published;index:idx_course_status_sort,priority:1" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Chapter struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CourseID   uint      `gorm:"not null;uniqueIndex:idx_chapter_course_slug;index:idx_chapter_course_status,priority:1" json:"course_id"`
	Title      string    `gorm:"size:200;not null" json:"title"`
	Slug       string    `gorm:"size:120;not null;uniqueIndex:idx_chapter_course_slug" json:"slug"`
	Summary    string    `gorm:"size:500" json:"summary"`
	Content    string    `gorm:"type:text" json:"content"`
	Sort       int       `gorm:"default:0;index:idx_chapter_course_status,priority:3" json:"sort"`
	Status     string     `gorm:"size:16;default:published;index:idx_chapter_course_status,priority:2" json:"status"`
	ReviewNote string     `gorm:"size:255" json:"review_note"`
	ReviewedBy string     `gorm:"size:64" json:"reviewed_by"`
	ReviewedAt *time.Time `json:"reviewed_at"`
	SourcePath string     `gorm:"size:255" json:"source_path"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type Quiz struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	ChapterID   uint   `gorm:"index;not null" json:"chapter_id"`
	Question    string `gorm:"type:text;not null" json:"question"`
	OptionsJSON string `gorm:"type:text" json:"-"`
	Answer      int    `json:"answer"`
	Explanation string `gorm:"type:text" json:"explanation"`
	Sort        int    `gorm:"default:0" json:"sort"`
}

type ChapterVersion struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ChapterID    uint      `gorm:"not null;index" json:"chapter_id"`
	Version      int       `gorm:"not null" json:"version"`
	Title        string    `gorm:"size:200" json:"title"`
	Summary      string    `gorm:"size:500" json:"summary"`
	Content      string    `gorm:"type:text" json:"content"`
	Status       string    `gorm:"size:16" json:"status"`
	QuizzesJSON  string    `gorm:"type:text" json:"-"`
	OperatorID   uint      `json:"operator_id"`
	OperatorName string    `gorm:"size:64" json:"operator_name"`
	Note         string    `gorm:"size:255" json:"note"`
	CreatedAt    time.Time `json:"created_at"`
}

type Progress struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_progress_user_chapter"`
	ChapterID uint      `gorm:"not null;uniqueIndex:idx_progress_user_chapter;index:idx_progress_chapter"`
	Completed bool      `gorm:"default:false;index:idx_progress_completed"`
	UpdatedAt time.Time
}

type Favorite struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_fav_user_course"`
	CourseID  uint      `gorm:"not null;uniqueIndex:idx_fav_user_course"`
	CreatedAt time.Time
}

type Note struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_note_user_chapter"`
	ChapterID uint      `gorm:"not null;uniqueIndex:idx_note_user_chapter"`
	Content   string    `gorm:"type:text"`
	UpdatedAt time.Time
}

type Comment struct {
	ID              uint      `gorm:"primaryKey"`
	UserID          uint      `gorm:"not null;index"`
	User            User      `gorm:"foreignKey:UserID" json:"user"`
	ChapterID       uint      `gorm:"not null;index;index:idx_comment_chapter_status,priority:1"`
	ParentID        *uint     `gorm:"index" json:"parent_id"`
	ReplyToUserID   *uint     `json:"reply_to_user_id"`
	ReplyToUsername string    `gorm:"size:64" json:"reply_to_username"`
	Content         string    `gorm:"type:text;not null" json:"content"`
	Status          string    `gorm:"size:16;default:visible;index:idx_comment_chapter_status,priority:2" json:"status"`
	CreatedAt       time.Time `gorm:"index:idx_comment_chapter_status,priority:3" json:"created_at"`
}

// Notification is an in-site message delivered to a user, e.g. when someone
// replies to their comment or an administrator hides a comment.
// Type values: reply | mention | audit.
type Notification struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index:idx_notification_user;index:idx_notification_user_read,priority:1" json:"-"`
	Type      string     `gorm:"size:32;index" json:"type"`
	ActorID   *uint      `json:"actor_id"`
	ActorName string     `gorm:"size:64" json:"actor_name"`
	CommentID *uint      `json:"comment_id"`
	ChapterID *uint      `json:"chapter_id"`
	CourseID  *uint      `json:"course_id"`
	Title     string     `gorm:"size:200" json:"title"`
	Content   string     `gorm:"size:500" json:"content"`
	Link      string     `gorm:"size:255" json:"link"`
	ReadAt    *time.Time `gorm:"index:idx_notification_user_read,priority:2" json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type QuizAttempt struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"index"`
	QuizID    uint      `gorm:"index"`
	Answer    int
	Correct   bool
	CreatedAt time.Time
}

type RunRecord struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     *uint     `gorm:"index"`
	Language   string    `gorm:"size:32;index"`
	Runner     string    `gorm:"size:16"`
	Code       string    `gorm:"type:text"`
	Stdout     string    `gorm:"type:text"`
	Stderr     string    `gorm:"type:text"`
	Status     string    `gorm:"size:16;index"`
	DurationMS int64
	CreatedAt  time.Time `gorm:"index"`
}

// AnalyticsEvent stores lightweight behavioral events used by the operations reports.
// Type values: page_view | dwell | quiz_start | quiz_submit | run_code | search.
type AnalyticsEvent struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Date      string    `gorm:"size:10;index:idx_analytics_date_type,priority:1" json:"date"`
	Type      string    `gorm:"size:32;index:idx_analytics_date_type,priority:2" json:"type"`
	RefID     uint      `gorm:"index" json:"ref_id"`
	VisitorID string    `gorm:"size:64;index" json:"visitor_id"`
	UserID    *uint     `gorm:"index" json:"user_id"`
	Value     int64     `json:"value"`
	Meta      string    `gorm:"size:255;index" json:"meta"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

type LearningPath struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Slug      string    `gorm:"uniqueIndex;size:120;not null" json:"slug"`
	Summary   string    `gorm:"size:500" json:"summary"`
	Cover     string    `gorm:"size:255" json:"cover"`
	Level     string    `gorm:"size:16;default:beginner" json:"level"`
	Status    string    `gorm:"size:16;default:published;index:idx_path_status_sort,priority:1" json:"status"`
	Sort      int       `gorm:"default:0;index:idx_path_status_sort,priority:2" json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LearningPathCourse struct {
	ID       uint `gorm:"primaryKey" json:"id"`
	PathID   uint `gorm:"not null;index;uniqueIndex:idx_path_course" json:"path_id"`
	CourseID uint `gorm:"not null;index;uniqueIndex:idx_path_course" json:"course_id"`
	Sort     int  `gorm:"default:0" json:"sort"`
}

type WrongQuestion struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index;uniqueIndex:idx_wrong_user_quiz" json:"user_id"`
	QuizID     uint      `gorm:"not null;index;uniqueIndex:idx_wrong_user_quiz" json:"quiz_id"`
	WrongCount int       `gorm:"default:1" json:"wrong_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// SiteSetting stores per-site branding / theme configuration as key/value pairs.
type SiteSetting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// APIToken is a personal access token for the open API. Only the SHA-256 hash
// of the token is stored; the plaintext value is shown once at creation time.
type APIToken struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `gorm:"not null;index" json:"-"`
	Name       string     `gorm:"size:64;not null" json:"name"`
	Prefix     string     `gorm:"size:16" json:"prefix"`
	TokenHash  string     `gorm:"size:128;uniqueIndex;not null" json:"-"`
	Scopes     string     `gorm:"size:255" json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// Webhook receives asynchronous HTTP callbacks for subscribed platform events.
type Webhook struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	URL            string     `gorm:"size:500;not null" json:"url"`
	Secret         string     `gorm:"size:128" json:"secret"`
	Events         string     `gorm:"size:255" json:"-"`
	Active         bool       `gorm:"default:true" json:"active"`
	LastStatus     int        `json:"last_status"`
	LastDeliveryAt *time.Time `json:"last_delivery_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// WebhookDelivery records one event delivery (including every retry attempt)
// so failures can be inspected and manually retried.
// Status values: pending (waiting for retry) | success | failed.
type WebhookDelivery struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	WebhookID      uint       `gorm:"not null;index:idx_webhook_delivery,priority:1" json:"webhook_id"`
	Event          string     `gorm:"size:64" json:"event"`
	URL            string     `gorm:"size:500" json:"url"`
	Payload        string     `gorm:"type:text" json:"-"`
	Status         string     `gorm:"size:16;index:idx_webhook_delivery_status,priority:1" json:"status"`
	Attempts       int        `json:"attempts"`
	MaxAttempts    int        `json:"max_attempts"`
	ResponseStatus int        `json:"response_status"`
	Error          string     `gorm:"size:500" json:"error"`
	DurationMS     int64      `json:"duration_ms"`
	NextRetryAt    *time.Time `gorm:"index:idx_webhook_delivery_status,priority:2" json:"next_retry_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	CreatedAt      time.Time  `gorm:"index" json:"created_at"`
}
