package worker

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestVideoForegroundRejectsUnboundedOrRemoteInput(t *testing.T) {
	c, _, _ := fixture()
	c.VideoOverlay = &VideoOverlay{File: "person.mp4", Mask: "alpha.mkv", SourceFPS: 30, Frames: 4, CropWidth: 32, CropHeight: 32, Width: 32, Height: 32}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Frames = 5
	if c.Validate() == nil {
		t.Fatal("short foreground accepted")
	}
	c.Frames = 4
	c.VideoOverlay.File = "https://example.com/person.mp4"
	if c.Validate() == nil {
		t.Fatal("remote foreground accepted")
	}
}

func TestRealVideoForegroundPreservesFullFrameOrder(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SBGFX_TEST_FFMPEG"), os.Getenv("SBGFX_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("FFmpeg integration not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dir := t.TempDir()
	colour, mask := filepath.Join(dir, "original.mkv"), filepath.Join(dir, "mask.mkv")
	generate := func(filter, output string) {
		cmd := exec.CommandContext(ctx, ffmpeg, "-v", "error", "-f", "lavfi", "-i", filter, "-frames:v", "20", "-c:v", "ffv1", output)
		hideProcess(cmd)
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("generate foreground: %v: %s", err, log)
		}
	}
	generate("nullsrc=s=64x64:r=30,format=rgb24,geq=r='30+N*9':g=0:b=0", colour)
	generate("nullsrc=s=32x32:r=30,format=gray,geq=lum='if(lt(X,16),0,255)'", mask)
	c, _, o := fixture()
	c.Frames, c.Warmup = 20, 0
	c.VideoOverlay = &VideoOverlay{File: colour, Mask: mask, SourceFPS: 30, Frames: 20, CropX: 16, CropY: 16, CropWidth: 32, CropHeight: 32, X: 16, Y: 16, Width: 32, Height: 32}
	o.Output, o.FFmpeg, o.FFprobe = filepath.Join(dir, "composited.mp4"), ffmpeg, ffprobe
	r, err := Run(ctx, c, o)
	if err != nil || !r.Passed || r.Frames != 20 {
		t.Fatalf("foreground render failed: %v %+v", err, r)
	}
	decode := exec.CommandContext(ctx, ffmpeg, "-v", "error", "-i", o.Output, "-an", "-pix_fmt", "rgb24", "-f", "rawvideo", "pipe:1")
	hideProcess(decode)
	pixels, err := decode.Output()
	if err != nil || len(pixels) != 20*64*64*3 {
		t.Fatal("foreground changed frame count", err, len(pixels))
	}
	red := func(frame, x int) byte { return pixels[(frame*64*64+32*64+x)*3] }
	for i := 0; i < 20; i++ {
		if red(i, 24) > 10 || red(i, 8) > 10 {
			t.Fatal("mask or placement leaked outside foreground")
		}
		if i > 0 && red(i, 40) < red(i-1, 40)-2 {
			t.Fatal("foreground video looped or reversed")
		}
	}
	if red(19, 40)-red(0, 40) < 140 {
		t.Fatal("complete source timeline did not advance")
	}
}
