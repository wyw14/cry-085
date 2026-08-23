package httptransport

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry-085/internal/application"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"net/http"
	"strconv"
)

type Handler struct {
	Workflows *application.WorkflowService
	Merges    *application.MergeService
	Reports   *application.ReportService
	Validate  *validator.Validate
}
type branchInput struct {
	Actor      string `json:"actor" validate:"required"`
	Repository string `json:"repository" validate:"required"`
	Template   string `json:"template" validate:"required"`
	Name       string `json:"name" validate:"required"`
	Source     string `json:"source" validate:"required"`
}
type mergeInput struct {
	Actor      string `json:"actor" validate:"required"`
	Repository string `json:"repository" validate:"required"`
	Source     string `json:"source" validate:"required"`
	Target     string `json:"target" validate:"required"`
	Title      string `json:"title" validate:"required"`
}
type reviewInput struct {
	Actor    string `json:"actor" validate:"required"`
	Expected int64  `json:"expected"`
	Approved bool   `json:"approved"`
	Comment  string `json:"comment"`
}

func (h *Handler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func (h *Handler) Ready(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"status": "ready"}) }
func (h *Handler) ListRepositories(c *gin.Context) {
	org := c.Query("organization")
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	order := c.DefaultQuery("order", "name")
	items := h.Workflows.Store.ListRepositories(org, offset, limit, order)
	c.JSON(http.StatusOK, gin.H{"items": items, "offset": offset, "limit": limit})
}
func (h *Handler) CreateBranch(c *gin.Context) {
	var in branchInput
	if err := c.ShouldBindJSON(&in); err != nil || h.Validate.Struct(in) != nil {
		WriteError(c, 400, "invalid_request", "branch input is invalid")
		return
	}
	b, err := h.Workflows.CreateBranch(c.Request.Context(), in.Actor, in.Repository, in.Template, in.Name, in.Source)
	if err != nil {
		WriteError(c, 409, "branch_rejected", err.Error())
		return
	}
	c.JSON(http.StatusCreated, b)
}
func (h *Handler) OpenMerge(c *gin.Context) {
	var in mergeInput
	if err := c.ShouldBindJSON(&in); err != nil || h.Validate.Struct(in) != nil {
		WriteError(c, 400, "invalid_request", "merge input is invalid")
		return
	}
	r, err := h.Merges.Open(c.Request.Context(), in.Actor, in.Repository, in.Source, in.Target, in.Title)
	if err != nil {
		WriteError(c, 409, "merge_rejected", err.Error())
		return
	}
	c.JSON(http.StatusCreated, r)
}
func (h *Handler) Review(c *gin.Context) {
	var in reviewInput
	if err := c.ShouldBindJSON(&in); err != nil || h.Validate.Struct(in) != nil {
		WriteError(c, 400, "invalid_request", "review input is invalid")
		return
	}
	r, err := h.Merges.Review(c.Request.Context(), in.Actor, c.Param("id"), in.Expected, in.Approved, in.Comment)
	if err != nil {
		WriteError(c, 409, "review_rejected", err.Error())
		return
	}
	c.JSON(http.StatusOK, r)
}
func (h *Handler) Check(c *gin.Context) {
	r, err := h.Merges.Check(c.Request.Context(), c.Param("id"), c.Query("name"), c.Query("passed") == "true", c.Query("details"))
	if err != nil {
		WriteError(c, 409, "check_rejected", err.Error())
		return
	}
	c.JSON(http.StatusOK, r)
}
func (h *Handler) Merge(c *gin.Context) {
	r, err := h.Merges.Merge(c.Request.Context(), c.Param("id"))
	if err != nil {
		WriteError(c, 409, "merge_rejected", err.Error())
		return
	}
	c.JSON(http.StatusOK, r)
}
func (h *Handler) Report(c *gin.Context) {
	r, err := h.Reports.Build(c.Request.Context(), c.Param("repository"))
	if err != nil {
		WriteError(c, 500, "report_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, r)
}
func NewHandler(store *memory.Store) *Handler {
	ids := &platform.SequenceIDs{Prefix: "id"}
	clock := platform.SystemClock{}
	return &Handler{Workflows: &application.WorkflowService{Store: store, Clock: clock, IDs: ids}, Merges: &application.MergeService{Store: store, Clock: clock, IDs: ids}, Reports: &application.ReportService{Store: store, Clock: clock}, Validate: validator.New()}
}
func (h *Handler) Router() http.Handler { return NewRouter(h) }
