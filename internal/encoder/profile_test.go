package encoder

import (
	"slices"
	"strings"
	"testing"
)

func TestBuildArgsCPU_H264(t *testing.T) {
	got, err := BuildArgs(Spec{
		Backend: BackendCPU, Codec: CodecH264, Quality: 60, Intensity: IntensityBalanced,
		InputPath: "in.mkv", OutputPath: "out.mp4",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{
		"-hide_banner", "-loglevel", "error", "-nostdin", "-y",
		"-i", "in.mkv",
		"-c:v", "libx264", "-crf", "29", "-preset", "medium",
		"-c:a", "copy",
		"-movflags", "+faststart",
		"out.mp4",
	}
	if !slices.Equal(got, want) {
		t.Errorf("args mismatch:\n got=%v\nwant=%v", got, want)
	}
}

func TestBuildArgsNVENC_OrderAndHwaccelBeforeInput(t *testing.T) {
	got, err := BuildArgs(Spec{
		Backend: BackendNVENC, Codec: CodecH264, Quality: 60, Intensity: IntensityMax,
		InputPath: "in.mp4", OutputPath: "out.mp4",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	iHw := slices.Index(got, "cuda")
	iInput := slices.Index(got, "-i")
	if iHw == -1 || iInput == -1 || iHw > iInput {
		t.Errorf("hwaccel must come before -i; got %v", got)
	}
	for _, want := range []string{"h264_nvenc", "-rc", "vbr", "-cq", "-b:v", "0", "-preset", "p7", "-tune", "hq"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q in %v", want, got)
		}
	}
}

func TestBuildArgsVAAPI_UsesDeviceAndHwupload(t *testing.T) {
	got, err := BuildArgs(Spec{
		Backend: BackendVAAPI, Codec: CodecH264, Quality: 50, Intensity: IntensityBalanced,
		InputPath: "in.mp4", OutputPath: "out.mkv", VAAPIDevice: "/dev/dri/renderD129",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Contains(got, "/dev/dri/renderD129") {
		t.Errorf("custom vaapi device not used: %v", got)
	}
	if !slices.Contains(got, "format=nv12,hwupload") {
		t.Errorf("missing hwupload filter: %v", got)
	}
	// .mkv must NOT get faststart.
	if slices.Contains(got, "+faststart") {
		t.Errorf("mkv output should not include faststart: %v", got)
	}
}

func TestBuildArgsRejectsUnsupportedCodec(t *testing.T) {
	_, err := BuildArgs(Spec{
		Backend: BackendVideoToolbox, Codec: CodecAV1,
		InputPath: "in.mp4", OutputPath: "out.mp4",
	})
	if err == nil || !strings.Contains(err.Error(), "does not support codec") {
		t.Errorf("expected unsupported-codec error, got %v", err)
	}
}

func TestQualityMappingMonotonicAndClamped(t *testing.T) {
	if qpFromQuality(0) != 51 {
		t.Errorf("qp(0) = %d, want 51", qpFromQuality(0))
	}
	if got := qpFromQuality(100); got != 15 {
		t.Errorf("qp(100) = %d, want 15", got)
	}
	// out-of-range clamps
	if qpFromQuality(-10) != 51 || qpFromQuality(200) != 15 {
		t.Errorf("qp clamp failed: %d %d", qpFromQuality(-10), qpFromQuality(200))
	}
	// monotonic non-increasing as quality rises
	prev := 100
	for q := 0; q <= 100; q++ {
		v := qpFromQuality(q)
		if v > prev {
			t.Fatalf("qp not monotonic at q=%d (%d > %d)", q, v, prev)
		}
		prev = v
	}
	// AV1 wider range, VideoToolbox identity-ish
	if av1CrfFromQuality(0) != 63 {
		t.Errorf("av1 crf(0) = %d, want 63", av1CrfFromQuality(0))
	}
	if vtQualityFromQuality(0) != 1 || vtQualityFromQuality(60) != 60 {
		t.Errorf("vt mapping wrong: %d %d", vtQualityFromQuality(0), vtQualityFromQuality(60))
	}
}
