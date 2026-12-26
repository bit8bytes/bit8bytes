package main

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/bit8bytes/bit8bytes/internal/organization"
	"github.com/bit8bytes/x/httperr"
	"github.com/bit8bytes/x/validator"
)

type organizationListData struct {
	baseData
	Organizations []organization.Organization
}

func (h *organizationHandlers) GetList(w http.ResponseWriter, r *http.Request) *httperr.Error {
	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}
	return h.html.Render(w, r, http.StatusOK, "pages/organizations.tmpl", organizationListData{
		baseData:      newBaseTemplateData(r),
		Organizations: orgs,
	})
}

type organizationForm struct {
	Name     string
	ParentID string
	validator.Validator
}

func (f *organizationForm) validate() bool {
	f.Check(validator.NotBlank(f.Name), "name", "Name is required")
	if f.ParentID != "" {
		_, err := uuid.Parse(f.ParentID)
		f.Check(err == nil, "parent_id", "Parent organization is invalid")
	}
	return f.Valid()
}

type organizationNewData struct {
	baseData
	Form          organizationForm
	Organizations []organization.Organization
}

func (h *organizationHandlers) GetNew(w http.ResponseWriter, r *http.Request) *httperr.Error {
	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}
	return h.html.Render(w, r, http.StatusOK, "pages/organizations_new.tmpl", organizationNewData{
		baseData:      newBaseTemplateData(r),
		Organizations: orgs,
	})
}

func (h *organizationHandlers) PostCreate(w http.ResponseWriter, r *http.Request) *httperr.Error {
	if err := r.ParseForm(); err != nil {
		return httperr.BadRequest(err)
	}

	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}

	fail := func(f organizationForm) *httperr.Error {
		return h.html.Render(w, r, http.StatusUnprocessableEntity, "pages/organizations_new.tmpl", organizationNewData{
			baseData:      newBaseTemplateData(r),
			Form:          f,
			Organizations: orgs,
		})
	}

	form := organizationForm{
		Name:     strings.TrimSpace(r.PostForm.Get("name")),
		ParentID: strings.TrimSpace(r.PostForm.Get("parent_id")),
	}

	if !form.validate() {
		return fail(form)
	}

	o := organization.Organization{Name: form.Name}
	if form.ParentID != "" {
		pid, _ := uuid.Parse(form.ParentID)
		o.ParentID = &pid
	}

	if _, err := h.organization.Create(r.Context(), o); err != nil {
		return httperr.InternalServerError(err)
	}

	http.Redirect(w, r, "/organizations", http.StatusSeeOther)
	return nil
}

type organizationEditData struct {
	baseData
	Organization  organization.Organization
	Form          organizationForm
	Organizations []organization.Organization
}

func (h *organizationHandlers) GetEdit(w http.ResponseWriter, r *http.Request) *httperr.Error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httperr.BadRequest(err)
	}

	org, err := h.organization.Get(r.Context(), id)
	if errors.Is(err, organization.ErrNotFound) {
		return httperr.NotFound(err)
	}
	if err != nil {
		return httperr.InternalServerError(err)
	}

	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}

	parentIDStr := ""
	if org.ParentID != nil {
		parentIDStr = org.ParentID.String()
	}

	return h.html.Render(w, r, http.StatusOK, "pages/organizations_edit.tmpl", organizationEditData{
		baseData:      newBaseTemplateData(r),
		Organization:  org,
		Form:          organizationForm{Name: org.Name, ParentID: parentIDStr},
		Organizations: orgs,
	})
}

func (h *organizationHandlers) PostUpdate(w http.ResponseWriter, r *http.Request) *httperr.Error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httperr.BadRequest(err)
	}

	if err := r.ParseForm(); err != nil {
		return httperr.BadRequest(err)
	}

	org, err := h.organization.Get(r.Context(), id)
	if errors.Is(err, organization.ErrNotFound) {
		return httperr.NotFound(err)
	}
	if err != nil {
		return httperr.InternalServerError(err)
	}

	orgs, err := h.organization.List(r.Context())
	if err != nil {
		return httperr.InternalServerError(err)
	}

	fail := func(f organizationForm) *httperr.Error {
		return h.html.Render(w, r, http.StatusUnprocessableEntity, "pages/organizations_edit.tmpl", organizationEditData{
			baseData:      newBaseTemplateData(r),
			Organization:  org,
			Form:          f,
			Organizations: orgs,
		})
	}

	form := organizationForm{
		Name:     strings.TrimSpace(r.PostForm.Get("name")),
		ParentID: strings.TrimSpace(r.PostForm.Get("parent_id")),
	}

	if !form.validate() {
		return fail(form)
	}

	org.Name = form.Name
	org.ParentID = nil
	if form.ParentID != "" {
		pid, _ := uuid.Parse(form.ParentID)
		org.ParentID = &pid
	}

	if _, err := h.organization.Update(r.Context(), org); err != nil {
		return httperr.InternalServerError(err)
	}

	http.Redirect(w, r, "/organizations/"+id.String(), http.StatusSeeOther) //nolint:gosec // safe: id is a validated uuid.UUID
	return nil
}

func (h *organizationHandlers) PostDelete(w http.ResponseWriter, r *http.Request) *httperr.Error {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httperr.BadRequest(err)
	}

	if err := h.organization.Delete(r.Context(), id); err != nil {
		return httperr.InternalServerError(err)
	}

	http.Redirect(w, r, "/organizations", http.StatusSeeOther)
	return nil
}
