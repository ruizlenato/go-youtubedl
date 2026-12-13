package youtubedl

import (
	"errors"
	"testing"
)

func TestIsVideoDownloadable(t *testing.T) {
	tests := []struct {
		name            string
		status          string
		reason          string
		playableInEmbed bool
		isVideoPage     bool
		wantErr         error
		wantStatus      string
	}{
		{
			name:   "ok",
			status: "OK",
		},
		{
			name:    "login required bot check",
			status:  "LOGIN_REQUIRED",
			reason:  "Sign in to confirm you\u2019re not a bot",
			wantErr: ErrBotCheck,
		},
		{
			name:    "unplayable bot check",
			status:  "UNPLAYABLE",
			reason:  "Sign in to confirm you're not a bot",
			wantErr: ErrBotCheck,
		},
		{
			name:    "age restricted",
			status:  "LOGIN_REQUIRED",
			reason:  "Sign in to confirm your age",
			wantErr: ErrLoginRequired,
		},
		{
			name:    "private video",
			status:  "LOGIN_REQUIRED",
			reason:  "This video is private",
			wantErr: ErrVideoPrivate,
		},
		{
			name:            "geoblocked does not trigger embed fallback",
			status:          "UNPLAYABLE",
			reason:          "The uploader has not made this video available in your country",
			playableInEmbed: false,
			wantStatus:      "UNPLAYABLE",
		},
		{
			name:            "unavailable error does not trigger embed fallback",
			status:          "ERROR",
			reason:          "This video is unavailable",
			playableInEmbed: false,
			wantStatus:      "ERROR",
		},
		{
			name:            "embed disabled triggers embed fallback",
			status:          "UNPLAYABLE",
			reason:          "Playback on other websites has been disabled by the video owner",
			playableInEmbed: false,
			wantErr:         ErrNotPlayableInEmbed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pr playerResponseData
			pr.PlayabilityStatus.Status = tt.status
			pr.PlayabilityStatus.Reason = tt.reason
			pr.PlayabilityStatus.PlayableInEmbed = tt.playableInEmbed

			v := &Video{}
			err := v.isVideoDownloadable(pr, tt.isVideoPage)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got err %v, want %v", err, tt.wantErr)
				}
				return
			}
			if tt.wantStatus != "" {
				var ps *ErrPlayabiltyStatus
				if !errors.As(err, &ps) {
					t.Fatalf("got err %v, want *ErrPlayabiltyStatus", err)
				}
				if ps.Status != tt.wantStatus || ps.Reason != tt.reason {
					t.Fatalf("got status=%q reason=%q, want status=%q reason=%q", ps.Status, ps.Reason, tt.wantStatus, tt.reason)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
		})
	}
}
