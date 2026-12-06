package models

import "time"

type SkillBundle struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID            string `gorm:"type:uuid;not null"`
	Name             string `gorm:"not null"`
	Description      string
	CurrentVersionID *string `gorm:"type:uuid"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CurrentVersion   *SkillBundleVersion `gorm:"foreignKey:CurrentVersionID"`
}

type SkillBundleVersion struct {
	ID            string            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SkillBundleID string            `gorm:"type:uuid;not null"`
	Version       int               `gorm:"not null"`
	Source        SkillBundleSource `gorm:"embedded;embeddedPrefix:source_"`
	CreatedAt     time.Time
}

type SkillBundleSourceType string

const (
	SkillBundleSourceInline  SkillBundleSourceType = "inline"
	SkillBundleSourceArchive SkillBundleSourceType = "archive"
	SkillBundleSourceGitHub  SkillBundleSourceType = "github"
)

type SkillBundleSource struct {
	Type    SkillBundleSourceType `gorm:"not null" json:"type"`
	Inline  *InlineSkillSource    `gorm:"embedded;embeddedPrefix:inline_" json:"inline,omitempty"`
	Archive *ArchiveSkillSource   `gorm:"embedded;embeddedPrefix:archive_" json:"archive,omitempty"`
	GitHub  *GitHubSkillSource    `gorm:"embedded;embeddedPrefix:github_" json:"github,omitempty"`
}

type InlineSkillSource struct {
	FileID string `gorm:"type:uuid" json:"fileId"`
}

type ArchiveSkillSource struct {
	FileID string `gorm:"type:uuid" json:"fileId"`
}

type GitHubSkillSource struct {
	URL  string `json:"url"`
	Ref  string `json:"ref"`
	Path string `json:"path,omitempty"`
}
