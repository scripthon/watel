package wa

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/store"
	"google.golang.org/protobuf/proto"
)

// restoreIdentity undoes applyCompanionMode, which changes whatsmeow's
// package-level defaults, so tests do not leak into each other.
func restoreIdentity(t *testing.T) {
	t.Helper()
	payload := proto.Clone(store.BaseClientPayload).(*waWa6.ClientPayload)
	props := proto.Clone(store.DeviceProps).(*waCompanionReg.DeviceProps)
	t.Cleanup(func() {
		store.BaseClientPayload = payload
		store.DeviceProps = props
	})
}

func TestApplyCompanionModeWebKeepsLibraryDefaults(t *testing.T) {
	restoreIdentity(t)
	before := proto.Clone(store.BaseClientPayload)
	beforeProps := proto.Clone(store.DeviceProps)

	if err := applyCompanionMode(ModeWeb); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(before, store.BaseClientPayload) || !proto.Equal(beforeProps, store.DeviceProps) {
		t.Error("web mode must keep whatsmeow's default identity, as the bridge used before modes existed")
	}
}

func TestApplyCompanionModeAndroid(t *testing.T) {
	restoreIdentity(t)
	if err := applyCompanionMode(ModeAndroid); err != nil {
		t.Fatal(err)
	}
	if got := store.BaseClientPayload.GetUserAgent().GetPlatform(); got != waWa6.ClientPayload_UserAgent_ANDROID {
		t.Errorf("platform = %v, want ANDROID", got)
	}
	if store.BaseClientPayload.WebInfo != nil {
		t.Error("android mode must drop webInfo, as Baileys does")
	}
	if got := store.DeviceProps.GetPlatformType(); got != waCompanionReg.DeviceProps_ANDROID_PHONE {
		t.Errorf("device platform = %v, want ANDROID_PHONE", got)
	}
}

func TestApplyCompanionModeSMBKeepsWebInfo(t *testing.T) {
	restoreIdentity(t)
	if err := applyCompanionMode(ModeSMB); err != nil {
		t.Fatal(err)
	}
	if got := store.BaseClientPayload.GetUserAgent().GetPlatform(); got != waWa6.ClientPayload_UserAgent_SMB_ANDROID {
		t.Errorf("platform = %v, want SMB_ANDROID", got)
	}
	if store.BaseClientPayload.WebInfo == nil {
		t.Error("smb mode must keep webInfo; Business registration fails without it")
	}
}

func TestApplyCompanionModeRejectsUnknown(t *testing.T) {
	restoreIdentity(t)
	if err := applyCompanionMode("ios"); err == nil {
		t.Error("expected an error for an unknown mode")
	}
}

func TestCheckPairedMode(t *testing.T) {
	dir := t.TempDir()
	saved := filepath.Join(dir, "saved.mode")
	if err := os.WriteFile(saved, []byte("android\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing.mode")

	for _, tc := range []struct {
		name    string
		paired  bool
		file    string
		mode    string
		wantErr bool
	}{
		{"not paired yet: any mode", false, missing, ModeAndroid, false},
		{"same mode as recorded", true, saved, ModeAndroid, false},
		{"different mode than recorded", true, saved, ModeWeb, true},
		{"old session without a record counts as web", true, missing, ModeWeb, false},
		{"old web session asked to be android", true, missing, ModeAndroid, true},
	} {
		err := checkPairedMode(tc.paired, tc.file, tc.mode)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
		if err != nil && !strings.Contains(err.Error(), "pair") {
			t.Errorf("%s: error %q should tell how to fix it (pair again)", tc.name, err)
		}
	}
}
