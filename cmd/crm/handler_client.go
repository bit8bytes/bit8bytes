package main

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/bit8bytes/bit8bytes/internal/client"
	"github.com/bit8bytes/bit8bytes/internal/organization"
	"github.com/bit8bytes/x/httperr"
	"github.com/bit8bytes/x/validator"
)

type clientListData struct {
	baseData
	Clients []client.WithStage
}

func (h *clientHandlers) GetList(w http.ResponseWriter, r *http.Request) *httperr.Error {
	clients, err := h.client.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}
	return h.html.Render(w, r, http.StatusOK, "pages/clients.tmpl", clientListData{
		baseData: newBaseTemplateData(r),
		Clients:  clients,
	})
}

type clientForm struct {
	FirstName      string
	MiddleName     string
	LastName       string
	Email          string
	Phone          string
	OrganizationID string
	StageID        string
	Notes          string
	validator.Validator
}

func (f *clientForm) validate() bool {
	f.Check(validator.NotBlank(f.FirstName), "first_name", "First name is required")
	f.Check(validator.NotBlank(f.LastName), "last_name", "Last name is required")
	f.Check(validator.NotBlank(f.StageID), "stage_id", "Stage is required")
	return f.Valid()
}

type clientNewData struct {
	baseData
	Stages        []client.Stage
	Organizations []organization.Organization
	Form          clientForm
}

func (h *clientHandlers) GetNew(w http.ResponseWriter, r *http.Request) *httperr.Error {
	stages, err := h.client.ListStages(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}
	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}
	return h.html.Render(w, r, http.StatusOK, "pages/clients_new.tmpl", clientNewData{
		baseData:      newBaseTemplateData(r),
		Stages:        stages,
		Organizations: orgs,
	})
}

func (h *clientHandlers) PostCreate(w http.ResponseWriter, r *http.Request) *httperr.Error {
	if err := r.ParseForm(); err != nil {
		return httperr.BadRequest(err)
	}

	fail := func(f clientForm) *httperr.Error {
		stages, err := h.client.ListStages(r.Context())
		if err != nil {
			return httperr.InternalServerError(err)
		}
		orgs, err := h.organization.List(r.Context())
		if err != nil {
			return httperr.InternalServerError(err)
		}
		return h.html.Render(w, r, http.StatusUnprocessableEntity, "pages/clients_new.tmpl", clientNewData{
			baseData:      newBaseTemplateData(r),
			Stages:        stages,
			Organizations: orgs,
			Form:          f,
		})
	}

	form := clientForm{
		FirstName:      strings.TrimSpace(r.PostForm.Get("first_name")),
		MiddleName:     strings.TrimSpace(r.PostForm.Get("middle_name")),
		LastName:       strings.TrimSpace(r.PostForm.Get("last_name")),
		Email:          strings.TrimSpace(r.PostForm.Get("email")),
		Phone:          strings.TrimSpace(r.PostForm.Get("phone")),
		OrganizationID: r.PostForm.Get("organization_id"),
		StageID:        r.PostForm.Get("stage_id"),
		Notes:          strings.TrimSpace(r.PostForm.Get("notes")),
	}

	if !form.validate() {
		return fail(form)
	}

	stageID, err := uuid.Parse(form.StageID)
	if err != nil {
		return httperr.BadRequest(err)
	}

	c := client.Client{
		FirstName: form.FirstName,
		LastName:  form.LastName,
		StageID:   stageID,
	}
	if form.MiddleName != "" {
		c.MiddleName = &form.MiddleName
	}
	if form.Email != "" {
		c.Email = &form.Email
	}
	if form.Phone != "" {
		c.Phone = &form.Phone
	}
	if form.OrganizationID != "" {
		orgID, err := uuid.Parse(form.OrganizationID)
		if err != nil {
			return httperr.BadRequest(err)
		}
		c.OrganizationID = &orgID
	}
	if form.Notes != "" {
		c.Notes = &form.Notes
	}

	if _, err := h.client.Create(r.Context(), c); err != nil {
		return httperr.InternalServerError(err)
	}

	http.Redirect(w, r, "/clients", http.StatusSeeOther)
	return nil
}

type clientEditData struct {
	baseData
	Client        client.Client
	Stages        []client.Stage
	Organizations []organization.Organization
	Form          clientForm
}

func (h *clientHandlers) GetEdit(w http.ResponseWriter, r *http.Request) *httperr.Error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httperr.BadRequest(err)
	}

	c, err := h.client.Get(r.Context(), id)
	if errors.Is(err, client.ErrNotFound) {
		return httperr.NotFound(err)
	}
	if err != nil {
		return httperr.InternalServerError(err)
	}

	stages, err := h.client.ListStages(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}
	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}

	form := clientForm{
		FirstName: c.FirstName,
		LastName:  c.LastName,
		StageID:   c.StageID.String(),
	}
	if c.MiddleName != nil {
		form.MiddleName = *c.MiddleName
	}
	if c.Email != nil {
		form.Email = *c.Email
	}
	if c.Phone != nil {
		form.Phone = *c.Phone
	}
	if c.OrganizationID != nil {
		form.OrganizationID = c.OrganizationID.String()
	}
	if c.Notes != nil {
		form.Notes = *c.Notes
	}

	return h.html.Render(w, r, http.StatusOK, "pages/clients_edit.tmpl", clientEditData{
		baseData:      newBaseTemplateData(r),
		Client:        c,
		Stages:        stages,
		Organizations: orgs,
		Form:          form,
	})
}

func (h *clientHandlers) PostUpdate(w http.ResponseWriter, r *http.Request) *httperr.Error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httperr.BadRequest(err)
	}

	if err := r.ParseForm(); err != nil {
		return httperr.BadRequest(err)
	}

	c, err := h.client.Get(r.Context(), id)
	if errors.Is(err, client.ErrNotFound) {
		return httperr.NotFound(err)
	}
	if err != nil {
		return httperr.InternalServerError(err)
	}

	fail := func(f clientForm) *httperr.Error {
		stages, err := h.client.ListStages(r.Context())
		if err != nil {
			return httperr.InternalServerError(err)
		}
		orgs, err := h.organization.List(r.Context())
		if err != nil {
			return httperr.InternalServerError(err)
		}
		return h.html.Render(w, r, http.StatusUnprocessableEntity, "pages/clients_edit.tmpl", clientEditData{
			baseData:      newBaseTemplateData(r),
			Client:        c,
			Stages:        stages,
			Organizations: orgs,
			Form:          f,
		})
	}

	form := clientForm{
		FirstName:      strings.TrimSpace(r.PostForm.Get("first_name")),
		MiddleName:     strings.TrimSpace(r.PostForm.Get("middle_name")),
		LastName:       strings.TrimSpace(r.PostForm.Get("last_name")),
		Email:          strings.TrimSpace(r.PostForm.Get("email")),
		Phone:          strings.TrimSpace(r.PostForm.Get("phone")),
		OrganizationID: r.PostForm.Get("organization_id"),
		StageID:        r.PostForm.Get("stage_id"),
		Notes:          strings.TrimSpace(r.PostForm.Get("notes")),
	}

	if !form.validate() {
		return fail(form)
	}

	stageID, err := uuid.Parse(form.StageID)
	if err != nil {
		return httperr.BadRequest(err)
	}

	updated := client.Client{
		ID:        id,
		FirstName: form.FirstName,
		LastName:  form.LastName,
		StageID:   stageID,
	}
	if form.MiddleName != "" {
		updated.MiddleName = &form.MiddleName
	}
	if form.Email != "" {
		updated.Email = &form.Email
	}
	if form.Phone != "" {
		updated.Phone = &form.Phone
	}
	if form.OrganizationID != "" {
		orgID, err := uuid.Parse(form.OrganizationID)
		if err != nil {
			return httperr.BadRequest(err)
		}
		updated.OrganizationID = &orgID
	}
	if form.Notes != "" {
		updated.Notes = &form.Notes
	}

	if _, err := h.client.Update(r.Context(), updated); err != nil {
		return httperr.InternalServerError(err)
	}

	http.Redirect(w, r, "/clients/"+id.String(), http.StatusSeeOther) //nolint:gosec // safe: id is a validated uuid.UUID
	return nil
}

func (h *clientHandlers) PostDelete(w http.ResponseWriter, r *http.Request) *httperr.Error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httperr.BadRequest(err)
	}

	if err := h.client.Delete(r.Context(), id); err != nil {
		return httperr.InternalServerError(err)
	}

	http.Redirect(w, r, "/clients", http.StatusSeeOther)
	return nil
}
