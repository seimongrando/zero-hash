package user

import (
	"encoding/json"
	"net/http"
)

// @Summary Create a new User
// @Tags users
// @Accept json
// @Produce json
// @Param body body User true "User payload"
// @Success 201 {object}  User
// @Failure 400 {string}  string "invalid json"
// @Failure 400 {string}  string "data validation"
// @Router /v1/users [post]
func (h *handler) Create(w http.ResponseWriter, r *http.Request) {
	var in User
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	out, err := h.userService.Create(r.Context(), in.Username, in.DateOfBirth, in.DocumentNumber)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
