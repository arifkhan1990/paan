// Package governance implements committees, meetings, resolutions, elections
// with their lifecycle, and member complaints (PA-17, PA-18).
package governance

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/models"
	"app/policies"
	"app/support"
)

type CommitteeRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	TermStart   string `json:"term_start"`
	TermEnd     string `json:"term_end"`
}

func (f *CommitteeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(4000)),
	)
}

func Committees(r *web.Request) *web.Response {
	committees, err := model.Query[models.Committee]().OrderByDesc("is_active").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(committees)
}

func ShowCommittee(r *web.Request) *web.Response {
	committee, err := model.FromRoute[models.Committee](r, "committee")
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.CommitteeMember]().
		Where("committee_id", "=", committee.ID).
		With("user").
		OrderBy("position").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"committee": committee, "members": members})
}

func StoreCommittee(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CommitteeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	committee := models.Committee{
		Name:        form.Name,
		Slug:        support.Slug(form.Name),
		Description: optional(form.Description),
	}
	if parsed, err := date.Parse(form.TermStart); err == nil {
		committee.TermStart = &parsed
	}
	if parsed, err := date.Parse(form.TermEnd); err == nil {
		committee.TermEnd = &parsed
	}

	if err := model.Create(r, &committee); err != nil {
		return web.Fail(err)
	}

	return web.Created(committee)
}

type MemberRequest struct {
	UserID   int64  `json:"user_id"`
	Position string `json:"position"`
}

func (f *MemberRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.Position, rule.Required, rule.Max(120)),
	)
}

// CommitteeMembers is the public roster required by the API contract
// (openapi committeeMemberIndex). Private member data is not part of it.
func CommitteeMembers(r *web.Request) *web.Response {
	committee, err := model.FromRoute[models.Committee](r, "committee")
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.CommitteeMember]().
		Where("committee_id", "=", committee.ID).
		With("user").
		OrderBy("position").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(members)
}

func StoreCommitteeMember(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	committee, err := model.FromRoute[models.Committee](r, "committee")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MemberRequest]()
	if err != nil {
		return web.Fail(err)
	}

	member := models.CommitteeMember{
		CommitteeID: committee.ID,
		UserID:      form.UserID,
		Position:    form.Position,
	}
	if err := model.Create(r, &member); err != nil {
		return web.Fail(err)
	}

	return web.Created(member)
}

type MeetingRequest struct {
	Title       string `json:"title"`
	ScheduledAt string `json:"scheduled_at"`
	Location    string `json:"location"`
}

func (f *MeetingRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.ScheduledAt, rule.Required),
		rule.Field(&f.Location, rule.Max(300)),
	)
}

func Meetings(r *web.Request) *web.Response {
	meetings, err := model.Query[models.Meeting]().OrderByDesc("scheduled_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(meetings)
}

func ShowMeeting(r *web.Request) *web.Response {
	meeting, err := model.FromRoute[models.Meeting](r, "meeting")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(meeting)
}

func StoreMeeting(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MeetingRequest]()
	if err != nil {
		return web.Fail(err)
	}
	scheduled, err := time.Parse(time.RFC3339, form.ScheduledAt)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("scheduled_at must be an RFC 3339 timestamp.")})
	}

	user := models.CurrentUser(r.Context())
	meeting := models.Meeting{
		Title:       form.Title,
		ScheduledAt: scheduled,
		Location:    optional(form.Location),
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &meeting); err != nil {
		return web.Fail(err)
	}

	return web.Created(meeting)
}

type MinutesRequest struct {
	Minutes string `json:"minutes"`
}

func (f *MinutesRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Minutes, rule.Required, rule.Max(50000)),
	)
}

func StoreMinutes(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	meeting, err := model.FromRoute[models.Meeting](r, "meeting")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MinutesRequest]()
	if err != nil {
		return web.Fail(err)
	}

	meeting.Minutes = &form.Minutes
	meeting.Status = "completed"
	if err := model.Save(r, &meeting); err != nil {
		return web.Fail(err)
	}

	return web.JSON(meeting)
}

type ResolutionRequest struct {
	MeetingID string `json:"meeting_id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Status    string `json:"status"`
}

func (f *ResolutionRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
		rule.Field(&f.Status, rule.In("proposed", "passed", "rejected")),
	)
}

func Resolutions(r *web.Request) *web.Response {
	resolutions, err := model.Query[models.Resolution]().OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resolutions)
}

func StoreResolution(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ResolutionRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	resolution := models.Resolution{
		Title:     form.Title,
		Body:      form.Body,
		Status:    form.Status,
		CreatedBy: user.ID,
	}
	if resolution.Status == "" {
		resolution.Status = "proposed"
	}
	if form.MeetingID != "" {
		meetingID := uuid.MustParse(form.MeetingID)
		resolution.MeetingID = &meetingID
	}

	if err := model.Create(r, &resolution); err != nil {
		return web.Fail(err)
	}

	return web.Created(resolution)
}

type ElectionRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	OpensAt     string `json:"opens_at"`
	ClosesAt    string `json:"closes_at"`
}

func (f *ElectionRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(4000)),
	)
}

func Elections(r *web.Request) *web.Response {
	elections, err := model.Query[models.Election]().
		With("candidates.user").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(elections)
}

func ShowElection(r *web.Request) *web.Response {
	election, err := model.FromRoute[models.Election](r, "election")
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.Election]().
		Where("id", "=", election.ID).
		With("candidates.user").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func StoreElection(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ElectionRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	election := models.Election{
		Title:       form.Title,
		Slug:        support.Slug(form.Title) + "-" + uuid.New().String()[:8],
		Description: optional(form.Description),
		CreatedBy:   user.ID,
	}
	if opens, err := time.Parse(time.RFC3339, form.OpensAt); err == nil {
		election.OpensAt = &opens
	}
	if closes, err := time.Parse(time.RFC3339, form.ClosesAt); err == nil {
		election.ClosesAt = &closes
	}

	if err := model.Create(r, &election); err != nil {
		return web.Fail(err)
	}

	return web.Created(election)
}

func OpenElection(r *web.Request) *web.Response {
	return electionTransition(r, "open")
}

func CloseElection(r *web.Request) *web.Response {
	return electionTransition(r, "closed")
}

type CandidateRequest struct {
	UserID    int64  `json:"user_id"`
	Position  string `json:"position"`
	Manifesto string `json:"manifesto"`
}

func (f *CandidateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.Position, rule.Required, rule.Max(120)),
		rule.Field(&f.Manifesto, rule.Max(20000)),
	)
}

func StoreCandidate(r *web.Request) *web.Response {
	election, err := model.FromRoute[models.Election](r, "election")
	if err != nil {
		return web.Fail(err)
	}
	if election.Status != "draft" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Candidates can only be added before the election opens.")})
	}

	form, err := r.Validate[CandidateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	userID := form.UserID
	if userID == 0 {
		userID = user.ID
	}
	if userID != user.ID {
		if err := requireGovernance(r); err != nil {
			return web.Fail(err)
		}
	}

	candidate := models.ElectionCandidate{
		ElectionID: election.ID,
		UserID:     userID,
		Position:   form.Position,
		Manifesto:  optional(form.Manifesto),
	}
	if err := model.Create(r, &candidate); err != nil {
		return web.Fail(err)
	}

	return web.Created(candidate)
}

type BallotRequest struct {
	CandidateID string `json:"candidate_id"`
}

func (f *BallotRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CandidateID, rule.Required, rule.UUID),
	)
}

func StoreBallot(r *web.Request) *web.Response {
	election, err := model.FromRoute[models.Election](r, "election")
	if err != nil {
		return web.Fail(err)
	}
	if election.Status != "open" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Voting is not open.")})
	}

	form, err := r.Validate[BallotRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	candidate, err := model.Query[models.ElectionCandidate]().
		Where("id", "=", form.CandidateID).
		Where("election_id", "=", election.ID).
		First(r)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("Candidate not found in this election.")})
	}
	if candidate.UserID == user.ID {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("Candidates cannot vote for themselves.")})
	}

	voted, err := model.Query[models.ElectionBallot]().
		Where("election_id", "=", election.ID).
		Where("voter_id", "=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if voted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You have already voted.")})
	}

	ballot := models.ElectionBallot{
		ElectionID:  election.ID,
		VoterID:     user.ID,
		CandidateID: candidate.ID,
	}
	if err := model.Create(r, &ballot); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"message": "Vote recorded."})
}

type resultRow struct {
	CandidateID uuid.UUID `json:"candidate_id"`
	Votes       int64     `json:"votes"`
}

func Results(r *web.Request) *web.Response {
	election, err := model.FromRoute[models.Election](r, "election")
	if err != nil {
		return web.Fail(err)
	}

	rows, err := db.Table("election_ballots").
		Select("candidate_id").
		SelectRaw("count(*) as votes").
		Where("election_id", "=", election.ID).
		GroupBy("candidate_id").
		OrderByDesc("votes").
		Get[resultRow](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"election_id": election.ID,
		"status":      election.Status,
		"results":     rows,
	})
}

type ComplaintRequest struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (f *ComplaintRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
	)
}

func Complaints(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	query := model.Query[models.Complaint]().OrderByDesc("created_at")
	if !isGovernance(r) {
		query = query.Where("complainant_id", "=", user.ID)
	}

	complaints, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(complaints)
}

func StoreComplaint(r *web.Request) *web.Response {
	form, err := r.Validate[ComplaintRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	complaint := models.Complaint{
		ComplainantID: user.ID,
		Subject:       form.Subject,
		Body:          form.Body,
	}
	if err := model.Create(r, &complaint); err != nil {
		return web.Fail(err)
	}

	return web.Created(complaint)
}

type ResolveRequest struct {
	Resolution string `json:"resolution"`
	Status     string `json:"status"`
}

func (f *ResolveRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Resolution, rule.Required, rule.Max(10000)),
		rule.Field(&f.Status, rule.In("investigating", "resolved", "dismissed")),
	)
}

func ResolveComplaint(r *web.Request) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	complaint, err := model.FromRoute[models.Complaint](r, "complaint")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ResolveRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	complaint.Resolution = &form.Resolution
	complaint.HandledBy = &user.ID
	complaint.Status = form.Status
	if complaint.Status == "" {
		complaint.Status = "resolved"
	}
	if err := model.Save(r, &complaint); err != nil {
		return web.Fail(err)
	}

	return web.JSON(complaint)
}

func electionTransition(r *web.Request, status string) *web.Response {
	if err := requireGovernance(r); err != nil {
		return web.Fail(err)
	}

	election, err := model.FromRoute[models.Election](r, "election")
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if status == "open" {
		if election.Status != "draft" {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a draft election can be opened.")})
		}
		election.OpensAt = &now
	}
	if status == "closed" {
		if election.Status != "open" {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only an open election can be closed.")})
		}
		election.ClosesAt = &now
	}

	election.Status = status
	if err := model.Save(r, &election); err != nil {
		return web.Fail(err)
	}

	return web.JSON(election)
}

func requireGovernance(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("association_president", "general_secretary", "super_administrator"))
}

func isGovernance(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("association_president", "general_secretary", "super_administrator", "auditor")) == nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
