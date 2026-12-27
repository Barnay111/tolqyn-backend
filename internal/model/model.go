// Package model holds the domain types and the JSON shapes of the API. Field names, enum
// values and null handling mirror the former Java DTOs so existing clients keep working.
package model

import (
	"time"

	"github.com/google/uuid"
)

// Roles (stored in user_roles.role).
const (
	RoleUser      = "ROLE_USER"
	RoleOrganizer = "ROLE_ORGANIZER"
	RoleModerator = "ROLE_MODERATOR"
	RoleAdmin     = "ROLE_ADMIN"
)

// User statuses.
const (
	UserActive  = "ACTIVE"
	UserBlocked = "BLOCKED"
	UserDeleted = "DELETED"
)

// Organization verification statuses and member roles.
const (
	OrgPending  = "PENDING"
	OrgVerified = "VERIFIED"
	OrgRejected = "REJECTED"

	MemberOwner = "OWNER"
)

// Event enums.
const (
	PubDraft         = "DRAFT"
	PubPendingReview = "PENDING_REVIEW"
	PubPublished     = "PUBLISHED"
	PubRejected      = "REJECTED"
	PubArchived      = "ARCHIVED"

	EventScheduled = "SCHEDULED"
)

var (
	EventFormats    = []string{"OFFLINE", "ONLINE", "HYBRID"}
	TargetAudiences = []string{"SCHOOL", "STUDENT", "SPECIALIST", "ENTREPRENEUR", "ALL"}
)

func Contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

type City struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Code string    `json:"code"`
}

type Category struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description *string   `json:"description"`
}

type Tag struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type User struct {
	ID                uuid.UUID
	Email             string
	PasswordHash      string
	FullName          string
	City              *City
	PreferredLanguage string
	Status            string
	Roles             []string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (u *User) HasRole(role string) bool { return Contains(u.Roles, role) }

type UserProfileResponse struct {
	ID                uuid.UUID `json:"id"`
	Email             string    `json:"email"`
	FullName          string    `json:"fullName"`
	City              *City     `json:"city"`
	PreferredLanguage string    `json:"preferredLanguage"`
	Status            string    `json:"status"`
	Roles             []string  `json:"roles"`
	CreatedAt         time.Time `json:"createdAt"`
}

func (u *User) Profile() UserProfileResponse {
	return UserProfileResponse{
		ID: u.ID, Email: u.Email, FullName: u.FullName, City: u.City,
		PreferredLanguage: u.PreferredLanguage, Status: u.Status, Roles: nonNil(u.Roles), CreatedAt: u.CreatedAt,
	}
}

type AuthResponse struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	TokenType    string    `json:"tokenType"`
	UserID       uuid.UUID `json:"userId"`
	Email        string    `json:"email"`
	FullName     string    `json:"fullName"`
	Roles        []string  `json:"roles"`
}

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Token     string
	ExpiresAt time.Time
	Revoked   bool
}

type Organization struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	Description        *string   `json:"description"`
	Contacts           *string   `json:"contacts"`
	VerificationStatus string    `json:"verificationStatus"`
	CreatedByID        uuid.UUID `json:"createdById"`
	CreatedAt          time.Time `json:"createdAt"`
}

type OrganizationProfile struct {
	ID                   uuid.UUID `json:"id"`
	Name                 string    `json:"name"`
	Description          *string   `json:"description"`
	Contacts             *string   `json:"contacts"`
	PublishedEventsCount int64     `json:"publishedEventsCount"`
}

type Performer struct {
	Name        string  `json:"name"`
	Role        *string `json:"role"`
	Description *string `json:"description"`
	ImageURL    *string `json:"imageUrl"`
}

// Event is the full aggregate as loaded from the database.
type Event struct {
	ID                   uuid.UUID
	Title                string
	Description          string
	StartAt              time.Time
	EndAt                time.Time
	RegistrationDeadline *time.Time
	City                 *City
	Organization         *Organization
	Location             *string
	Format               string
	Price                *Decimal
	Currency             *string
	IsFree               bool
	HasCertificate       bool
	HasPrizes            bool
	PublicationStatus    string
	EventStatus          string
	SourceURL            *string
	ImageURL             *string // poster or cover picture
	RejectionReason      *string
	CreatedByID          uuid.UUID
	CreatedAt            time.Time
	UpdatedAt            time.Time
	PublishedAt          *time.Time
	Categories           []Category
	Tags                 []Tag
	TargetAudiences      []string
	Performers           []Performer
}

// EventResponse is the detailed view (GET /events/{id}, organizer and admin actions).
type EventResponse struct {
	ID                   uuid.UUID     `json:"id"`
	Title                string        `json:"title"`
	Description          string        `json:"description"`
	StartAt              time.Time     `json:"startAt"`
	EndAt                time.Time     `json:"endAt"`
	RegistrationDeadline *time.Time    `json:"registrationDeadline"`
	City                 *City         `json:"city"`
	Organization         *Organization `json:"organization"`
	Location             *string       `json:"location"`
	Format               string        `json:"format"`
	Price                *Decimal      `json:"price"`
	Currency             *string       `json:"currency"`
	IsFree               bool          `json:"isFree"`
	HasCertificate       bool          `json:"hasCertificate"`
	HasPrizes            bool          `json:"hasPrizes"`
	PublicationStatus    string        `json:"publicationStatus"`
	EventStatus          string        `json:"eventStatus"`
	SourceURL            *string       `json:"sourceUrl"`
	ImageURL             *string       `json:"imageUrl"`
	RejectionReason      *string       `json:"rejectionReason"`
	Categories           []Category    `json:"categories"`
	Tags                 []Tag         `json:"tags"`
	TargetAudiences      []string      `json:"targetAudiences"`
	Performers           []Performer   `json:"performers"`
	CreatedByID          uuid.UUID     `json:"createdById"`
	CreatedAt            time.Time     `json:"createdAt"`
	PublishedAt          *time.Time    `json:"publishedAt"`
}

// EventSummaryResponse is the list view (feeds, favorites, organizer lists).
type EventSummaryResponse struct {
	ID                   uuid.UUID   `json:"id"`
	Title                string      `json:"title"`
	Description          string      `json:"description"`
	StartAt              time.Time   `json:"startAt"`
	EndAt                time.Time   `json:"endAt"`
	RegistrationDeadline *time.Time  `json:"registrationDeadline"`
	City                 *City       `json:"city"`
	OrganizationName     *string     `json:"organizationName"`
	OrganizationID       *uuid.UUID  `json:"organizationId"`
	Location             *string     `json:"location"`
	Format               string      `json:"format"`
	Price                *Decimal    `json:"price"`
	Currency             *string     `json:"currency"`
	IsFree               bool        `json:"isFree"`
	HasCertificate       bool        `json:"hasCertificate"`
	HasPrizes            bool        `json:"hasPrizes"`
	PublicationStatus    string      `json:"publicationStatus"`
	EventStatus          string      `json:"eventStatus"`
	SourceURL            *string     `json:"sourceUrl"` // where to register or buy tickets: the organizer's site
	ImageURL             *string     `json:"imageUrl"`  // poster or cover picture
	Categories           []Category  `json:"categories"`
	Tags                 []Tag       `json:"tags"`
	TargetAudiences      []string    `json:"targetAudiences"`
	Performers           []Performer `json:"performers"`
	PublishedAt          *time.Time  `json:"publishedAt"`
}

func (e *Event) Response() EventResponse {
	return EventResponse{
		ID: e.ID, Title: e.Title, Description: e.Description, StartAt: e.StartAt, EndAt: e.EndAt,
		RegistrationDeadline: e.RegistrationDeadline, City: e.City, Organization: e.Organization,
		Location: e.Location, Format: e.Format, Price: e.Price, Currency: e.Currency, IsFree: e.IsFree,
		HasCertificate: e.HasCertificate, HasPrizes: e.HasPrizes, PublicationStatus: e.PublicationStatus,
		EventStatus: e.EventStatus, SourceURL: e.SourceURL, ImageURL: e.ImageURL, RejectionReason: e.RejectionReason,
		Categories: nonNil(e.Categories), Tags: nonNil(e.Tags), TargetAudiences: nonNil(e.TargetAudiences),
		Performers: nonNil(e.Performers), CreatedByID: e.CreatedByID, CreatedAt: e.CreatedAt, PublishedAt: e.PublishedAt,
	}
}

func (e *Event) Summary() EventSummaryResponse {
	s := EventSummaryResponse{
		ID: e.ID, Title: e.Title, Description: e.Description, StartAt: e.StartAt, EndAt: e.EndAt,
		RegistrationDeadline: e.RegistrationDeadline, City: e.City, Location: e.Location, Format: e.Format,
		Price: e.Price, Currency: e.Currency, IsFree: e.IsFree, HasCertificate: e.HasCertificate,
		HasPrizes: e.HasPrizes, PublicationStatus: e.PublicationStatus, EventStatus: e.EventStatus,
		SourceURL: e.SourceURL, ImageURL: e.ImageURL,
		Categories: nonNil(e.Categories), Tags: nonNil(e.Tags), TargetAudiences: nonNil(e.TargetAudiences),
		Performers: nonNil(e.Performers), PublishedAt: e.PublishedAt,
	}
	if e.Organization != nil {
		s.OrganizationName = &e.Organization.Name
		s.OrganizationID = &e.Organization.ID
	}
	return s
}

func Summaries(events []*Event) []EventSummaryResponse {
	out := make([]EventSummaryResponse, 0, len(events))
	for _, e := range events {
		out = append(out, e.Summary())
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
