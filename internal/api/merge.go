package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/FlexEbat/Netscribe/internal/model"
)

// mergeBody is the request of POST /api/devices/{id}/merge: the device to take over, and
// the versions of both devices the person saw.
type mergeBody struct {
	IntoID      int64 `json:"intoId"`
	Version     int64 `json:"version"`
	IntoVersion int64 `json:"intoVersion"`
}

// mergeDevice answers POST /api/devices/{id}/merge with 200 and the device that took over.
// The device {id} disappears: what hangs on it moves to intoId, and its MAC and addresses
// are kept so that the next scan finds intoId. 404 when {id} does not exist, 409 when one
// of the versions is no longer the current one, 400 for a target that does not exist, is
// the device itself or hosts containers, and for more tags or fields than a device may have.
func (s *server) mergeDevice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var body mergeBody
	if !decode(r, &body) || body.IntoID < 1 || body.Version < 1 || body.IntoVersion < 1 {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	p, _ := principal(r)
	d, err := s.repo.MergeDevices(r.Context(), id, body.IntoID, body.Version, body.IntoVersion, p.User.ID)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
		return
	case errors.Is(err, model.ErrVersionConflict):
		writeError(w, http.StatusConflict, "one of the devices was changed by someone else")
		return
	case errors.Is(err, model.ErrMergeSelf), errors.Is(err, model.ErrMergeTarget), errors.Is(err, model.ErrMergeHost),
		errors.Is(err, model.ErrTooManyTags), errors.Is(err, model.ErrTooManyFields):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		s.internalError(w, "merge devices", err)
		return
	}
	s.record(r, "device_merge", "ok", fmt.Sprintf("device %d into device %d", id, body.IntoID))
	s.changed()
	writeJSON(w, http.StatusOK, map[string]model.Device{"device": d})
}
