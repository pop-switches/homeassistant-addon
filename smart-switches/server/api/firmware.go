package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type FirmwareReleaseView struct {
	Repo        string     `json:"repo" example:"firmware"`
	Version     *string    `json:"version,omitempty" example:"v1.3.0" doc:"Latest release; unset until a check succeeds"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	URL         *string    `json:"url,omitempty" doc:"Release page on GitHub"`
	CheckedAt   *time.Time `json:"checkedAt,omitempty" doc:"Last check, successful or not"`
	LastError   *string    `json:"lastError,omitempty" doc:"Error of the last check, if it failed"`
	LastErrorAt *time.Time `json:"lastErrorAt,omitempty"`
}

type FirmwareReleasesResponse struct {
	Body FirmwareReleasesResponseBody
}

type FirmwareReleasesResponseBody struct {
	Releases []FirmwareReleaseView `json:"releases"`
}

func (s *server) firmwareReleases() *FirmwareReleasesResponse {
	statuses := s.releases.Statuses()
	views := make([]FirmwareReleaseView, 0, len(statuses))

	for _, st := range statuses {
		v := FirmwareReleaseView{
			Repo:        st.Repo,
			CheckedAt:   st.CheckedAt,
			LastErrorAt: st.LastErrorAt,
		}

		if st.Release != nil {
			v.Version = &st.Release.Version
			v.PublishedAt = &st.Release.PublishedAt
			v.URL = &st.Release.HTMLURL
		}

		if st.LastError != "" {
			v.LastError = &st.LastError
		}

		views = append(views, v)
	}

	return &FirmwareReleasesResponse{Body: FirmwareReleasesResponseBody{Releases: views}}
}

func (s *server) RegisterGetFirmwareReleases(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-firmware-releases",
		Path:        "/api/firmware/releases",
		Summary:     "Get the latest known release of each firmware repo",
	}, s.getFirmwareReleases)
}

func (s *server) getFirmwareReleases(ctx context.Context, _ *struct{}) (*FirmwareReleasesResponse, error) {
	return s.firmwareReleases(), nil
}

func (s *server) RegisterCheckFirmware(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		OperationID:   "check-firmware",
		Path:          "/api/firmware/check",
		DefaultStatus: http.StatusOK,
		Summary:       "Check GitHub for new firmware releases now",
		Description:   "Never installs anything. Failures are reported per repo in lastError.",
	}, s.checkFirmware)
}

func (s *server) checkFirmware(ctx context.Context, _ *struct{}) (*FirmwareReleasesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	s.releases.Check(ctx)

	return s.firmwareReleases(), nil
}
