package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"epaper/backend/usecase"
)

// jsLayout names the way epaper.js sets the pages (the script tag's
// data-layout; part of the name the browser gives the pages as set): raised
// when that way changes, so pages set by an earlier one are set again, in
// the readers' browsers and at night.
const jsLayout = "69"

// presetter tells a request is the night's pre-setting on this computer
// (tools/preset.ps1): it carries the e-paper's preset token (.env
// EPAPER_PRESET_TOKEN), which no reader has. It reads the e-paper as a
// subscriber does, and keeps the pages as set and the edition's PDF.
func (s *site) presetter(c *gin.Context) bool {
	got := c.GetHeader("X-Preset-Token")
	return s.presetToken != "" && got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(s.presetToken)) == 1
}

// laidGet is an edition's pages as set at night, by their name
// (/epaper/laid?key=…), with whether its PDF is made: the reader's browser
// shows them instead of setting them.
func (s *site) laidGet(c *gin.Context) {
	if !s.allowed(c, false) {
		return
	}
	pages, pdf, ok := s.presets.Laid(c.Query("key"))
	if !ok {
		c.Status(http.StatusNoContent) // (none: no error in the reader's console)
		return
	}
	c.Header("Cache-Control", "private, max-age=300")
	c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(`{"pdf":`+strconv.FormatBool(pdf)+`,"pages":`+pages+`}`))
}

// laidPost keeps the pages the night's pre-setting set: their name, the
// edition's date and Ver (as laid out when set), the script's way of
// setting them, each page's markup.
func (s *site) laidPost(c *gin.Context) {
	if !s.presetter(c) {
		c.Status(http.StatusForbidden)
		return
	}
	var in struct {
		Key, Date, Ver, Layout string
		Pages                  json.RawMessage
	}
	if err := json.NewDecoder(io.LimitReader(c.Request.Body, 80<<20)).Decode(&in); err != nil {
		c.String(http.StatusBadRequest, "no pages")
		return
	}
	if in.Layout != jsLayout {
		c.String(http.StatusConflict, "set by another way of setting the pages")
		return
	}
	switch err := s.presets.Keep(in.Key, in.Date, in.Ver, in.Layout, in.Pages); {
	case errors.Is(err, usecase.ErrStale):
		c.String(http.StatusConflict, err.Error())
	case err != nil:
		c.String(http.StatusBadRequest, err.Error())
	default:
		c.Status(http.StatusNoContent)
	}
}

// pdfGet is an edition's PDF, made at night of its pages as set (by their
// name: /epaper/pdf?key=…), to save: "DailyStar_2026-12-04.pdf".
func (s *site) pdfGet(c *gin.Context) {
	if !s.allowed(c, false) {
		return
	}
	file, date, ok := s.presets.PDF(c.Query("key"))
	if !ok {
		if c.Request.Method == http.MethodHead {
			c.Status(http.StatusNoContent) // (asked whether there is one: none, no error)
		} else {
			c.Status(http.StatusNotFound)
		}
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.FileAttachment(file, "DailyStar_"+date+".pdf")
}

// pdfPost keeps the edition's PDF the night's pre-setting made of the pages
// of key.
func (s *site) pdfPost(c *gin.Context) {
	if !s.presetter(c) {
		c.Status(http.StatusForbidden)
		return
	}
	if err := s.presets.KeepPDF(c.Query("key"), io.LimitReader(c.Request.Body, 300<<20)); err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

// presetDue are the dates the night's pre-setting is to set, and make the
// PDF of, the latest first.
func (s *site) presetDue(c *gin.Context) {
	if !s.presetter(c) {
		c.Status(http.StatusForbidden)
		return
	}
	c.JSON(http.StatusOK, s.presets.Due(jsLayout))
}
