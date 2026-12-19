package routes_validation

import (
	"aura/config"
	"aura/logging"
	"aura/mediux"
	"aura/utils/httpx"
	"net/http"
)

type ValidateMediuxInfo_Request struct {
	MediuxInfo config.Config_Mediux `json:"mediux_info"`
}

type ValidateMediuxInfo_Response struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
}

// ValidateMediuxInfo godoc
// @Summary      Check MediUX availability
// @Description  Check that the public MediUX API responds to the configuration request.
// @Tags         Validation
// @Accept       json
// @Produce      json
// @Param        mediux_info body ValidateMediuxInfo_Request true "Mediux Information to Validate"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=ValidateMediuxInfo_Response}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/validate/mediux [post]
func ValidateMediuxInfo(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Check MediUX API", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var req ValidateMediuxInfo_Request
	var response ValidateMediuxInfo_Response

	// Get the MediUX Info from the request body
	Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Mediux Info")
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	Err = mediux.CheckAPI(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		httpx.SendResponse(w, ld, response)
		return
	}

	response.Valid = true
	response.Message = "Successfully connected to MediUX"
	httpx.SendResponse(w, ld, response)
}
