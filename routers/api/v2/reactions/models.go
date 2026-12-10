// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package reactions

import (
	"fmt"

	"gitea.dev/modules/timeutil"

	"gorm.io/gorm"
)

// TODO: port the issue, comment and release models once the reaction service
// resolves its targets instead of returning ErrNotImplemented. Team discussion
// reactions have no backing tables in Gitea yet.

// Reaction represents a reaction on an issue, comment or release.
type Reaction struct {
	ID               int64              `gorm:"primaryKey"`
	UserID           int64              `gorm:"uniqueIndex:UQE_reaction_s,priority:1;not null"`
	IssueID          int64              `gorm:"uniqueIndex:UQE_reaction_s,priority:2;index:issue_comment,priority:1;not null"`
	CommentID        int64              `gorm:"uniqueIndex:UQE_reaction_s,priority:3;index:issue_comment,priority:2;index:IDX_reaction_comment_id;not null"`
	ReleaseID        int64              `gorm:"uniqueIndex:UQE_reaction_s,priority:4;index;not null;default:0"`
	OriginalAuthorID int64              `gorm:"uniqueIndex:UQE_reaction_s,priority:5;not null;default:0"`
	OriginalAuthor   string             `gorm:"uniqueIndex:UQE_reaction_s,priority:6;not null;default:''"`
	Type             string             `gorm:"uniqueIndex:UQE_reaction_s,priority:7;not null"`
	CreatedUnix      timeutil.TimeStamp `gorm:"index"`
}

// TableName returns the physical table name; GORM would otherwise pluralize it.
func (Reaction) TableName() string {
	return "reaction"
}

// FindReactionsByIssueID returns one page of reactions attached to an issue itself.
func FindReactionsByIssueID(db *gorm.DB, issueID int64, offset, limit int) ([]*Reaction, error) {
	reactions := make([]*Reaction, 0, limit)
	if err := db.Where("issue_id = ? AND comment_id = 0", issueID).
		Order("created_unix, id").
		Offset(offset).
		Limit(limit).
		Find(&reactions).Error; err != nil {
		return nil, fmt.Errorf("FindReactionsByIssueID: %w", err)
	}
	return reactions, nil
}

// FindReactionsByCommentID returns one page of reactions attached to a comment.
func FindReactionsByCommentID(db *gorm.DB, commentID int64, offset, limit int) ([]*Reaction, error) {
	reactions := make([]*Reaction, 0, limit)
	if err := db.Where("comment_id = ?", commentID).
		Order("created_unix, id").
		Offset(offset).
		Limit(limit).
		Find(&reactions).Error; err != nil {
		return nil, fmt.Errorf("FindReactionsByCommentID: %w", err)
	}
	return reactions, nil
}
